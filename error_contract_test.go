package twelvedata

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/fasthttp/websocket"
	"github.com/guregu/null/v6"
	"github.com/rs/zerolog"
	"github.com/soulgarden/twelvedata/dictionary"
	"github.com/soulgarden/twelvedata/request"
	"github.com/soulgarden/twelvedata/response"
	"github.com/valyala/fasthttp"
)

const (
	testErrorStatus    = "error"
	testSuccessStatus  = "success"
	testCreditsMessage = "You have run out of API credits"
)

func TestRESTErrorContract(t *testing.T) {
	const observedMessage = "Invalid **outputsize** provided: 1001. Accepts values in the range from 1 to 1000 inclusive."
	const invalidSize = 1001
	cases := []struct {
		name       string
		statusCode int
		apiCode    int64
		message    string
		body       string
	}{
		{name: "observed validation error", statusCode: http.StatusBadRequest, apiCode: 400, message: observedMessage},
		{name: "rate limit and insufficient credits", statusCode: http.StatusTooManyRequests, apiCode: 429, message: testCreditsMessage},
		{name: "legacy JSON error", statusCode: http.StatusOK, apiCode: 429, message: "Request throttled"},
		{name: "unclassified JSON error", statusCode: http.StatusForbidden, apiCode: 403, message: "Not available"},
		{name: "proxy text", statusCode: http.StatusBadGateway, body: "proxy unavailable"},
		{name: "redirect with valid JSON", statusCode: http.StatusFound, body: "{}"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := tc.body
			if tc.apiCode != 0 {
				body = apiErrorJSON(t, tc.apiCode, tc.message)
			}
			wantCredits := response.CreditCounts{Left: null.IntFrom(123), Used: null.IntFrom(42)}
			if tc.statusCode == http.StatusBadGateway {
				wantCredits = response.CreditCounts{Used: null.IntFrom(0)}
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if size := r.URL.Query().Get("outputsize"); size != "1001" {
					t.Errorf("outputsize on wire = %q", size)
				}
				if wantCredits.Left.Valid {
					w.Header().Set(dictionary.APICreditsLeft, strconv.FormatInt(wantCredits.Left.Int64, 10))
				}
				w.Header().Set(dictionary.APICreditsUsed, strconv.FormatInt(wantCredits.Used.Int64, 10))
				w.WriteHeader(tc.statusCode)
				_, _ = fmt.Fprint(w, body)
			}))
			defer server.Close()

			endpoint := NewEndpoint[request.GetStock, response.Stocks, response.Credits, error](newTestHTTPCli(server.URL), server.URL)
			_, credits, err := endpoint.Call(request.GetStock{OutputSize: invalidSize})
			details, ok := GetHTTPError(err)
			if !ok || details.StatusCode != tc.statusCode || string(details.Body) != body {
				t.Fatalf("HTTP details = %+v, error = %v", details, err)
			}
			if got := response.GetCreditCounts(credits); got != wantCredits {
				t.Fatalf("credits = %+v, want %+v", got, wantCredits)
			}
			if tc.apiCode != 0 {
				assertAPIError(t, err, tc.apiCode, tc.message)
			}
			if tc.statusCode == http.StatusBadRequest && !IsBadRequestError(err) {
				t.Fatal("expected bad request classification")
			}
			if tc.statusCode == http.StatusTooManyRequests && (!IsRateLimitError(err) || !IsInsufficientCreditsError(err)) {
				t.Fatal("expected both rate limit and insufficient credits classifications")
			}
		})
	}
}

func TestHTTPErrorBodyRemainsOwned(t *testing.T) {
	body := []byte("first response")
	err := NewHTTPError(http.StatusConflict, body, "", nil, nil)
	copy(body, "other response")
	details, ok := GetHTTPError(err)
	if !ok || string(details.Body) != "first response" {
		t.Fatalf("HTTP details after body reuse = %+v", details)
	}
}

func TestGetHTTPErrorWithNilConcreteError(t *testing.T) {
	var err *BadRequestError
	if _, ok := GetHTTPError(err); ok {
		t.Fatal("unexpected response details from a nil error")
	}
	if !IsHTTPError(err) {
		t.Fatal("expected HTTP error type")
	}
}

func TestWrapWithDomainErrorPreservesCause(t *testing.T) {
	original := errors.New("underlying error")
	apiError := &response.Error{Status: testErrorStatus, Code: null.IntFrom(429), Message: testCreditsMessage}
	err := WrapWithDomainError(original, apiError, http.StatusTooManyRequests, "https://api.twelvedata.com/test")
	if !errors.Is(err, original) || !IsRateLimitError(err) || !IsInsufficientCreditsError(err) {
		t.Fatalf("lost classification or cause: %v", err)
	}
	assertAPIError(t, err, apiError.Code.Int64, apiError.Message)
}

func TestDomainErrorWithoutHTTPStatus(t *testing.T) {
	cause := errors.New("batch item failed")
	apiError := &response.Error{Status: testErrorStatus, Code: null.IntFrom(429), Message: testCreditsMessage}
	wrapped := WrapWithDomainError(cause, apiError, -1, "")
	if !errors.Is(wrapped, cause) {
		t.Fatal("original cause was lost")
	}
	for _, err := range []error{ParseDomainError(apiError, 0, ""), wrapped} {
		if _, ok := GetHTTPError(err); ok || IsHTTPError(err) || !IsInsufficientCreditsError(err) {
			t.Fatalf("expected a domain error without an HTTP status: %v", err)
		}
		assertAPIError(t, err, apiError.Code.Int64, apiError.Message)
	}
}

func TestWrapWithDomainErrorKeepsExistingHTTPError(t *testing.T) {
	const uri = "https://example.test?apikey=test-credential"
	original := &BadRequestError{
		HTTPError: HTTPError{URL: uri},
		APIError:  &response.Error{Message: "invalid parameter"},
	}
	err := WrapWithDomainError(original, nil, http.StatusBadRequest, uri)
	var got *BadRequestError
	if !errors.As(err, &got) || got != original {
		t.Fatalf("got %T, want the supplied error", err)
	}
}

func TestHTTP200WithUnknownProviderCodeIsError(t *testing.T) {
	const body = `{"status":"error","code":"VALIDATION_FAILED","message":"invalid parameter"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, body)
	}))
	defer server.Close()

	endpoint := NewEndpoint[request.GetStock, response.Stocks, response.Credits, error](newTestHTTPCli(server.URL), server.URL)
	_, _, err := endpoint.Call(request.GetStock{})
	details, ok := GetHTTPError(err)
	if !ok || details.StatusCode != http.StatusOK || string(details.Body) != body {
		t.Fatalf("HTTP details = %+v, error = %v", details, err)
	}
	var apiError *response.Error
	if !errors.As(err, &apiError) || apiError.Code.Valid || apiError.Message != "invalid parameter" {
		t.Fatalf("structured API error = %+v", apiError)
	}
}

func TestRESTErrorPreservesResponse(t *testing.T) {
	const key = "test-rest-credential"
	const message = "Invalid apikey " + key
	const stockSymbol = "AAPL"
	body := "  " + apiErrorJSON(t, 400, message) + "\n"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("apikey") != key {
			t.Error("API key was not sent")
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprint(w, body)
	}))
	defer server.Close()

	var logs bytes.Buffer
	logger := zerolog.New(&logs)
	httpClient := NewHTTPCli(&fasthttp.Client{}, &Conf{Timeout: 1}, &logger)
	endpointURL := server.URL + "/stocks"
	endpoint := NewEndpoint[request.GetStock, response.Stocks, response.Credits, error](httpClient, endpointURL)
	_, _, err := endpoint.Call(request.GetStock{APIKey: request.APIKey{APIKey: key}, Symbol: stockSymbol})

	assertAPIError(t, err, 400, message)
	details, ok := GetHTTPError(err)
	if !ok || string(details.Body) != body || details.URL != endpointURL+"?apikey="+key+"&symbol="+stockSymbol {
		t.Fatalf("unexpected HTTP details: %+v", details)
	}
	assertNoCredentials(t, logs.String(), key)
}

func TestRESTTransportErrorPreservesCause(t *testing.T) {
	const key = "test-transport-credential"
	const endpointURL = "http://example.test/stock"
	original := &url.Error{Op: "dial", URL: endpointURL + "?apikey=" + key, Err: errors.New("dial stopped")}
	transport := &fasthttp.Client{Dial: func(_ string) (net.Conn, error) {
		return nil, original
	}}
	logger := zerolog.Nop()
	httpClient := NewHTTPCli(transport, &Conf{Timeout: 1}, &logger)
	endpoint := NewEndpoint[request.GetStock, response.Stocks, response.Credits, error](httpClient, endpointURL)
	_, _, err := endpoint.Call(request.GetStock{APIKey: request.APIKey{APIKey: key}})
	var got *url.Error
	if !errors.As(err, &got) || got != original || !errors.Is(err, original.Err) {
		t.Fatalf("lost transport cause or type: %v", err)
	}
}

func TestBatchErrorsPreserveItems(t *testing.T) {
	const outerKey = "test-batch-authorization"
	const itemKey = "test-batch-item-credential"
	const itemURL = "/stocks?apikey=" + itemKey
	itemError := apiErrorJSON(t, 400, outerKey+" and "+itemKey)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "apikey "+outerKey {
			t.Error("batch Authorization was not sent")
		}
		var input map[string]request.BatchRequest
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input["bad"].URL != itemURL {
			t.Error("batch item URL did not reach the server")
		}
		_, _ = fmt.Fprintf(w, "{\"status\":\"success\",\"data\":{\"good\":{\"status\":\"success\",\"response\":{\"price\":\"1.23\"}},\"bad\":{\"status\":\"error\",\"response\":%s}}}", itemError)
	}))
	defer server.Close()

	var logs bytes.Buffer
	logger := zerolog.New(&logs)
	httpClient := NewHTTPCli(&fasthttp.Client{}, &Conf{Timeout: 1}, &logger)
	cli := client{getBatches: NewEndpoint[request.GetBatches, response.Batches, response.Credits, error](httpClient, server.URL)}
	result, _, err := cli.GetBatches(request.GetBatches{
		APIKey:   request.APIKey{APIKey: outerKey},
		Requests: map[string]request.BatchRequest{"bad": {URL: itemURL}},
	})
	if err != nil || result.Data["good"].Status != testSuccessStatus || result.Data["bad"].Status != testErrorStatus {
		t.Fatalf("partial results = %+v, error = %v", result, err)
	}
	if got := string(result.Data["bad"].Response); got != itemError {
		t.Fatalf("batch item response = %q, want %q", got, itemError)
	}
	assertNoCredentials(t, logs.String(), outerKey, itemKey)
}

func TestWebSocketEventsPreserveProviderFields(t *testing.T) {
	const key = "test-websocket-event-credential"
	logger := zerolog.Nop()
	ws := NewWS(&Conf{APIKey: key}, &logger, nil)
	ws.ctx = t.Context()
	ws.routeMessage(fmt.Appendf(nil, "{\"event\":\"error\",\"code\":%q,\"message\":%q,\"status\":%q}", key, key, key))
	ws.routeMessage(fmt.Appendf(nil, "{\"event\":\"subscribe-status\",\"fails\":[{\"symbol\":%q,\"message\":%q}]}", key, key))

	select {
	case event := <-ws.ConsumeErrorEvents():
		if event.Code != key || event.Message != key || event.Status != key {
			t.Fatalf("unexpected error event: %+v", event)
		}
	default:
		t.Fatal("missing error event")
	}

	select {
	case event := <-ws.ConsumeStatusEvents():
		if len(event.Fails) != 1 || event.Fails[0].Symbol != key || event.Fails[0].Message != key {
			t.Fatalf("unexpected subscription status event: %+v", event)
		}
	default:
		t.Fatal("missing subscription status event")
	}
}

func TestWebSocketRejectedHandshake(t *testing.T) {
	const key = "test-websocket-credential"
	for _, status := range []int{http.StatusOK, http.StatusUnauthorized, http.StatusForbidden, http.StatusTooManyRequests} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			body := apiErrorJSON(t, int64(status), "Rejected key: "+key)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("apikey") != key {
					t.Error("WebSocket API key was not sent")
				}
				w.WriteHeader(status)
				_, _ = fmt.Fprint(w, body)
			}))
			defer server.Close()

			var logs bytes.Buffer
			logger := zerolog.New(&logs)
			ws := NewWS(&Conf{APIKey: key, BaseWSURL: strings.TrimPrefix(server.URL, "http://")}, &logger, nil)
			ws.url.Scheme = "ws"
			err := ws.Connect(t.Context())
			details, ok := GetHTTPError(err)
			if !ok || details.StatusCode != status || !IsWSConnectionError(err) || !errors.Is(err, websocket.ErrBadHandshake) {
				t.Fatalf("failed to preserve handshake status and cause: %+v, %v", details, err)
			}
			if string(details.Body) != body {
				t.Fatalf("handshake body = %q, want %q", details.Body, body)
			}
			if !strings.Contains(errors.Unwrap(err).Error(), fmt.Sprintf("HTTP %d", status)) {
				t.Fatalf("handshake cause is missing the HTTP status: %v", errors.Unwrap(err))
			}
			if details.URL != ws.url.String() {
				t.Fatalf("handshake URL = %q, want %q", details.URL, ws.url.String())
			}
			assertNoCredentials(t, logs.String(), key)
		})
	}
}

func TestWebSocketDialFailurePreservesCause(t *testing.T) {
	const key = "test-dial-credential"
	var logs bytes.Buffer
	logger := zerolog.New(&logs)
	dialErr := errors.New("synthetic dial failure")
	dialer := &websocket.Dialer{NetDialContext: func(_ context.Context, _, _ string) (net.Conn, error) {
		return nil, dialErr
	}}
	ws := NewWS(&Conf{APIKey: key, BaseWSURL: "example.test"}, &logger, dialer)
	err := ws.Connect(t.Context())
	cause := errors.Unwrap(err)
	if !errors.Is(cause, dialErr) || cause.Error() != dialErr.Error() || !strings.Contains(logs.String(), "WebSocket dial failed") {
		t.Fatal("expected the original dial error and a diagnostic log")
	}
	assertNoCredentials(t, logs.String(), key)
}

func TestWebSocketInvalidHostKeepsKeyOutOfLogs(t *testing.T) {
	const key = "test-invalid-host-credential"
	var logs bytes.Buffer
	logger := zerolog.New(&logs)
	ws := NewWS(&Conf{APIKey: key, BaseWSURL: "bad host"}, &logger, nil)
	var urlErr *url.Error
	if err := ws.Connect(t.Context()); !errors.As(err, &urlErr) || !strings.Contains(urlErr.URL, key) {
		t.Fatalf("expected the URL parse error with the request URL, got %v", err)
	}
	assertNoCredentials(t, logs.String(), key)
}

func apiErrorJSON(t *testing.T, code int64, message string) string {
	t.Helper()
	payload, err := json.Marshal(response.Error{Code: null.IntFrom(code), Message: message, Status: testErrorStatus})
	if err != nil {
		t.Fatal(err)
	}
	return string(payload)
}

func assertAPIError(t *testing.T, err error, code int64, message string) {
	t.Helper()
	var apiError *response.Error
	if !errors.As(err, &apiError) || !apiError.Code.Valid || apiError.Code.Int64 != code || apiError.Message != message {
		t.Fatalf("structured API error = %+v", apiError)
	}
}

func assertNoCredentials(t *testing.T, diagnostic string, values ...string) {
	t.Helper()
	if diagnostic == "" {
		t.Fatal("no logs were written")
	}
	for _, value := range values {
		if strings.Contains(diagnostic, value) {
			t.Fatal("logs exposed test credentials")
		}
	}
}
