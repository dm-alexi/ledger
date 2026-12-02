package ledger

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Money type represents money amount stored in a 64-bit signed integer.
// Only currencies that split 1:100 are supported.
type Money int64

// String representation of money amount.
func (m Money) String() string {
	sign := ""
	if m < 0 {
		sign = "-"
	}
	return fmt.Sprintf("%s%d.%02d", sign, abs(int64(m)/100), abs(int64(m)%100))
}

// ParseMoney interprets given string and returns a correspondent amount of money.
// Leading and trailing spaces are accepted. The string must contain only digits with 2 exceptions:
// 1) a leading sign is accepted;
// 2) a single decimal dot; if it is present there must be exactly two digits following it.
func ParseMoney(s string) (money Money, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("ledger: parse money %q: %w", s, err)
		}
	}()
	parts := strings.SplitN(strings.TrimSpace(s), ".", 2)
	amount, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, ErrParse
	}
	negative := parts[0][0] == '-'
	var fract int64
	if len(parts) == 2 {
		if len(parts[1]) != 2 || !isDigit(parts[1][0]) || !isDigit(parts[1][1]) {
			return 0, ErrParse
		}
		fract = int64((parts[1][0]-'0')*10 + parts[1][1] - '0')
	}
	if amount >= 0 && !negative {
		if amount > (math.MaxInt64-fract)/100 {
			return 0, ErrParse
		}
		amount = 100*amount + fract
	} else {
		if amount < (math.MinInt64+fract)/100 {
			return 0, ErrParse
		}
		amount = 100*amount - fract
	}
	return Money(amount), nil
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
