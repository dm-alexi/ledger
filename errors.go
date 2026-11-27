package ledger

import (
	"errors"
	"fmt"
)

// Generic Ledger errors
var (
	// ErrParse is returned by ParseMoney when given string cannot be interpreted as money amount.
	ErrParse = errors.New("failed to parse money from string")
	// ErrInvalidName is returned by Open when account name is invalid.
	ErrInvalidName = errors.New("invalid id name")
	// ErrInvalidAmount is returned by Transfer or Deposit when the given amount is invalid.
	ErrInvalidAmount = errors.New("invalid amount")
	// ErrNotFound is returned when operations are being performed on inexistent account.
	ErrNotFound = errors.New("account not found")
	// ErrAccountExists is returned by Open when account with given name already exists.
	ErrAccountExists = errors.New("account already exists")
)

// InsufficientFundsError is returned when account's current balance is insufficient to perform an operation.
type InsufficientFundsError struct {
	ID      string
	Balance Money
	Needed  Money
}

// Error message
func (e *InsufficientFundsError) Error() string {
	return fmt.Sprintf("not enough funds to perform transaction on ID %q; current balance: %s, needed: %s", e.ID, e.Balance, e.Needed)
}

// Is for error comparison
func (e *InsufficientFundsError) Is(target error) bool {
	if other, ok := target.(*InsufficientFundsError); ok {
		return *e == *other
	}
	return false
}
