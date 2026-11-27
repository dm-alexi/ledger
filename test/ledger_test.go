package ledger_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/dm-alexi/ledger"
)

func ExampleLedger_Transfer() {
	var ledger ledger.Ledger
	if err := ledger.Open("id1"); err != nil {
		fmt.Println(err)
	}
	if err := ledger.Open("id2"); err != nil {
		fmt.Println(err)
	}
	if err := ledger.Open("TestingAccount"); err != nil {
		fmt.Println(err)
	}

	if err := ledger.Deposit("id2", 5000); err != nil {
		fmt.Println(err)
	}
	if err := ledger.Deposit("id1", 1400); err != nil {
		fmt.Println(err)
	}

	if err := ledger.Transfer("id1", "id2", 600); err != nil {
		fmt.Println(err)
	}
	if err := ledger.Transfer("id1", "TestingAccount", 500); err != nil {
		fmt.Println(err)
	}
	if err := ledger.Transfer("id2", "id1", 300); err != nil {
		fmt.Println(err)
	}

	if err := ledger.WriteStatement(os.Stdout, "id1"); err != nil {
		fmt.Println(err)
	}
	// Output:
	// ext | Contragent                               |    Amount    |
	// ----+------------------------------------------+--------------|
	// *   |                                          |        14.00 |
	//     | id2                                      |        -6.00 |
	//     | TestingAccount                           |        -5.00 |
	//     | id2                                      |         3.00 |
}

func TestLedger(t *testing.T) {
	var l ledger.Ledger
	if err := l.Open("id1"); err != nil {
		t.Fatalf("Open(%s), got unexpected error %v", "id1", err)
	}
	if err := l.Open("id2"); err != nil {
		t.Fatalf("Open(%s), got unexpected error %v", "id2", err)
	}

	amount, err := ledger.ParseMoney("12535.10")
	if err != nil {
		t.Fatalf("ParseMoney(%s), got unexpected error %v", "12535.10", err)
	}
	if amount != 1253510 {
		t.Fatalf("ParseMoney(%s), got %v, expected %v", "12535.10", amount, 1253510)
	}

	if err := l.Deposit("id1", amount); err != nil {
		t.Fatalf("Deposit(%s, %s), got unexpected error %v", "id1", amount, err)
	}

	transferAmount := ledger.Money(5705)
	if err := l.Transfer("id1", "id2", 5705); err != nil {
		t.Fatalf("Transfer(%s, %s, %s), got unexpected error %v", "id1", "id2", transferAmount, err)
	}
	if balance, err := l.Balance("id2"); err != nil {
		t.Fatalf("Balance(%s), got unexpected error %v", "id2", err)
	} else if balance != transferAmount {
		t.Fatalf("Balance(%s), got %v, expected %v", "id2", balance, transferAmount)
	}
	balance, err := l.Balance("id1")
	if err != nil {
		t.Fatalf("Balance(%s), got unexpected error %v", "id1", err)
	}
	if balance.String() != "12478.05" {
		t.Fatalf("Balance(%s), got %v, expected %v", "id1", balance.String(), "12478.05")
	}
}
