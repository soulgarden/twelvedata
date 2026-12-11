package twelvedata

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/guregu/null/v6"
	"github.com/rs/zerolog"
	"github.com/soulgarden/twelvedata/dictionary"
	"github.com/soulgarden/twelvedata/response"
	"github.com/valyala/fasthttp"
)

// HTTPCli represents an HTTP client wrapper for API requests.
type HTTPCli struct {
	transport *fasthttp.Client
	cfg       *Conf
	logger    *zerolog.Logger
}

// NewHTTPCli creates a new HTTP client with the specified transport, configuration, and logger.
func NewHTTPCli(transport *fasthttp.Client, cfg *Conf, logger *zerolog.Logger) *HTTPCli {
	return &HTTPCli{transport: transport, cfg: cfg, logger: logger}
}

func (c *HTTPCli) makeRequest(uri string, resp *fasthttp.Response) (response.Credits, error) {
	return c.doRequest(http.MethodGet, uri, nil, nil, resp)
}

func (c *HTTPCli) doRequest(method string, uri string, headers map[string]string, body []byte, resp *fasthttp.Response) (response.Credits, error) {
	req := fasthttp.AcquireRequest()

	defer fasthttp.ReleaseRequest(req)

	req.SetRequestURI(uri)
	if method == "" {
		method = http.MethodGet
	}
	req.Header.SetMethod(method)

	for key, val := range headers {
		if val == "" {
			continue
		}
		req.Header.Set(key, val)
	}

	if body != nil {
		req.SetBody(body)
	}

	start := time.Now()

	if err := c.transport.DoTimeout(req, resp, time.Duration(c.cfg.Timeout)*time.Second); err != nil {
		c.logRequest(req, resp.StatusCode(), time.Since(start), err)

		if !errors.Is(err, fasthttp.ErrDialTimeout) {
			return nil, fmt.Errorf("http request: %w", err)
		}

		c.logger.Debug().Msg("retrying request after dial timeout")

		// Reset response to ensure clean state for retry
		resp.Reset()

		// Record new start time for retry logging
		retryStart := time.Now()

		if err := c.transport.DoTimeout(req, resp, time.Duration(c.cfg.Timeout)*time.Second); err != nil {
			c.logRequest(req, resp.StatusCode(), time.Since(retryStart), err)
			return nil, fmt.Errorf("http cli request: %w", err)
		}
		start = retryStart
	}

	c.logRequest(req, resp.StatusCode(), time.Since(start), nil)

	return c.getCredits(resp), nil
}

func (c *HTTPCli) getCredits(resp *fasthttp.Response) response.Credits {
	counts := response.CreditCounts{
		Left: c.readCreditHeader(resp, dictionary.APICreditsLeft),
		Used: c.readCreditHeader(resp, dictionary.APICreditsUsed),
	}
	if counts.Left.Valid && counts.Used.Valid {
		return response.NewCreditsImpl(counts.Left.Int64, counts.Used.Int64)
	}
	return &counts
}

func (c *HTTPCli) readCreditHeader(resp *fasthttp.Response, name string) null.Int {
	raw := resp.Header.Peek(name)
	if len(raw) == 0 {
		return null.Int{}
	}
	value, err := strconv.ParseInt(string(raw), 10, 64)
	if err != nil {
		c.logger.Warn().Err(err).Str("header", name).Msg("invalid API credits header")
		return null.Int{}
	}
	return null.IntFrom(value)
}

// logRequest omits the query string and headers because they carry the API key.
func (c *HTTPCli) logRequest(req *fasthttp.Request, statusCode int, duration time.Duration, err error) {
	var event *zerolog.Event

	switch {
	case err != nil:
		event = c.logger.Err(err) // nolint: zerologlint
	case !isHTTPSuccess(statusCode):
		event = c.logger.Error() // nolint: zerologlint
	default:
		event = c.logger.Debug() // nolint: zerologlint
	}

	event.
		Bytes("method", req.Header.Method()).
		Bytes("host", req.URI().Host()).
		Bytes("path", req.URI().Path()).
		Int("response code", statusCode).
		Dur("duration", duration).
		Msg("request")
}
