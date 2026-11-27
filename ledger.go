// Package ledger implements Ledger type with simple ledger functionality:
// open accounts, deposit money, transfer money between accounts.
package ledger

import (
	"fmt"
	"io"
	"math"
)

// Ledger is a ledger of money accounts. Not safe for concurrent use.
// The zero value for Ledger is an empty ledger ready to use.
type Ledger struct {
	book    map[string]Money
	journal []journalEntry
}

// journalEntry represents one entry in history journal.
type journalEntry struct {
	external bool
	from     string
	to       string
	amount   Money
}

// Open opens an account with given id. Empty id is not allowed.
func (l *Ledger) Open(id string) error {
	if id == "" {
		return fmt.Errorf("account id=%q: %w", id, ErrInvalidName)
	}
	if _, ok := l.book[id]; ok {
		return fmt.Errorf("account id=%q: %w", id, ErrAccountExists)
	}
	if l.book == nil {
		l.book = map[string]Money{}
	}
	l.book[id] = 0
	return nil
}

// Balance returns account current balance or error if account doesn't exist.
func (l *Ledger) Balance(id string) (Money, error) {
	balance, ok := l.book[id]
	if !ok {
		return 0, fmt.Errorf("account id=%q: %w", id, ErrNotFound)
	}
	return balance, nil
}

// Deposit adds amt to the account with given id. Returns error if account doesn't exist or amount is negative.
// Zero amount is a no-op.
func (l *Ledger) Deposit(id string, amt Money) error {
	balance, ok := l.book[id]
	if !ok {
		return fmt.Errorf("account id=%q: %w", id, ErrNotFound)
	}
	if amt == 0 {
		return nil
	}
	if amt < 0 || math.MaxInt64-amt < balance {
		return fmt.Errorf("account id=%q: %w", id, ErrInvalidAmount)
	}
	l.book[id] += amt
	l.journal = append(l.journal, journalEntry{external: true, to: id, amount: amt})
	return nil
}

// Transfer moves money between accounts. Transfer of zero amount or to the same account is a no-op.
func (l *Ledger) Transfer(from, to string, amt Money) error {
	fromBalance, ok := l.book[from]
	if !ok {
		return fmt.Errorf("account id=%q: %w", from, ErrNotFound)
	}
	toBalance, ok := l.book[to]
	if !ok {
		return fmt.Errorf("account id=%q: %w", to, ErrNotFound)
	}
	if from == to || amt == 0 {
		return nil
	}
	if amt < 0 {
		return fmt.Errorf("account id=%q: %w", from, ErrInvalidAmount)
	}
	if amt > fromBalance {
		return &InsufficientFundsError{ID: from, Balance: fromBalance, Needed: amt}
	}
	if math.MaxInt64-amt < toBalance {
		return fmt.Errorf("account id=%q: %w", to, ErrInvalidAmount)
	}
	l.book[from] -= amt
	l.book[to] += amt
	l.journal = append(l.journal, journalEntry{from: from, to: to, amount: amt})
	return nil
}

// WriteStatement writes account history to the provided writer.
func (l *Ledger) WriteStatement(w io.Writer, id string) error {
	_, ok := l.book[id]
	if !ok {
		return fmt.Errorf("account id=%q: %w", id, ErrNotFound)
	}
	if _, err := fmt.Fprint(w, "ext | Contragent                               |    Amount    |\n----+------------------------------------------+--------------|\n"); err != nil {
		return err
	}
	for _, entry := range l.journal {
		if entry.from == id || entry.to == id {
			var s string
			amount := entry.amount
			side := entry.from
			if entry.from == id {
				amount = -amount
				side = entry.to
			}
			if entry.external {
				s = fmt.Sprintf("*   | %-40.40s | %12s |\n", side, amount)
			} else {
				s = fmt.Sprintf("    | %-40.40s | %12s |\n", side, amount)
			}
			if _, err := fmt.Fprint(w, s); err != nil {
				return err
			}
		}
	}
	return nil
}
