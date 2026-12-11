package response

import "github.com/guregu/null/v6"

// Credits represents the interface for handling API credit information.
// Use GetCreditCounts to distinguish missing values from zero.
type Credits interface {
	GetCreditsLeft() int64
	GetCreditsUsed() int64
	SetCreditsLeft(val int64)
	SetCreditsUsed(val int64)
}

// CreditsImpl is the concrete implementation of the Credits interface.
type CreditsImpl struct {
	CreditsLeft int64
	CreditsUsed int64
}

// NewCreditsImpl creates a new CreditsImpl instance with the specified credits left and used values.
func NewCreditsImpl(creditsLeft int64, creditsUsed int64) Credits {
	return &CreditsImpl{CreditsLeft: creditsLeft, CreditsUsed: creditsUsed}
}

// SetCreditsLeft sets the number of API credits remaining.
func (c *CreditsImpl) SetCreditsLeft(val int64) {
	c.CreditsLeft = val
}

// SetCreditsUsed sets the number of API credits consumed by the current request.
func (c *CreditsImpl) SetCreditsUsed(val int64) {
	c.CreditsUsed = val
}

// GetCreditsLeft returns the number of API credits remaining.
func (c *CreditsImpl) GetCreditsLeft() int64 {
	return c.CreditsLeft
}

// GetCreditsUsed returns the number of API credits consumed by the current request.
func (c *CreditsImpl) GetCreditsUsed() int64 {
	return c.CreditsUsed
}

// CreditCounts holds the credits left and used, with Valid set for each available count.
type CreditCounts struct {
	Left null.Int
	Used null.Int
}

// GetCreditCounts returns the credit counts with their presence information.
func GetCreditCounts(credits Credits) CreditCounts {
	switch c := credits.(type) {
	case nil:
		return CreditCounts{}
	case *CreditCounts:
		if c == nil {
			return CreditCounts{}
		}
		return *c
	case *CreditsImpl:
		if c == nil {
			return CreditCounts{}
		}
	}
	return CreditCounts{
		Left: null.IntFrom(credits.GetCreditsLeft()),
		Used: null.IntFrom(credits.GetCreditsUsed()),
	}
}

// GetCreditsLeft returns the number of credits remaining, or zero if unavailable.
func (c *CreditCounts) GetCreditsLeft() int64 { return c.Left.ValueOrZero() }

// GetCreditsUsed returns the number of credits used, or zero if unavailable.
func (c *CreditCounts) GetCreditsUsed() int64 { return c.Used.ValueOrZero() }

// SetCreditsLeft sets the number of credits remaining.
func (c *CreditCounts) SetCreditsLeft(value int64) { c.Left = null.IntFrom(value) }

// SetCreditsUsed sets the number of credits used.
func (c *CreditCounts) SetCreditsUsed(value int64) { c.Used = null.IntFrom(value) }
