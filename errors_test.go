package ledger

import (
	"errors"
	"testing"
)

func TestErrors_Insufficient(t *testing.T) {
	var l Ledger
	l.Open("id1")
	l.Open("id2")
	err := l.Transfer("id1", "id2", 200)
	if _, ok := errors.AsType[*InsufficientFundsError](err); !ok {
		t.Errorf("InsufficientFundsError is not wrapped correctly")
	}
}
