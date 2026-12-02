package ledger

import (
	"errors"
	"maps"
	"math"
	"slices"
	"testing"
)

func TestLedger_Open(t *testing.T) {
	tests := []struct {
		name    string
		ledger  Ledger
		id      string
		want    Ledger
		wantErr error
	}{
		{
			name:    "Successful open",
			ledger:  Ledger{book: map[string]Money{"id1": 0}},
			id:      "id2",
			want:    Ledger{book: map[string]Money{"id1": 0, "id2": 0}},
			wantErr: nil,
		},
		{
			name:    "Empty ledger",
			ledger:  Ledger{},
			id:      "id2",
			want:    Ledger{book: map[string]Money{"id2": 0}},
			wantErr: nil,
		},
		{
			name:    "Empty id",
			ledger:  Ledger{book: map[string]Money{"id1": 0}},
			id:      "",
			want:    Ledger{book: map[string]Money{"id1": 0}},
			wantErr: ErrInvalidName,
		},
		{
			name:    "Id taken",
			ledger:  Ledger{book: map[string]Money{"id1": 0}},
			id:      "id1",
			want:    Ledger{book: map[string]Money{"id1": 0}},
			wantErr: ErrAccountExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.ledger.Open(tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Open(%s), got error %v, want error %v", tt.id, err, tt.wantErr)
			}
			if !maps.Equal(tt.ledger.book, tt.want.book) {
				t.Errorf("Open(%s), got %v, want %v", tt.id, tt.ledger, tt.want)
			}
		})
	}
}

func TestLedger_Balance(t *testing.T) {
	tests := []struct {
		name    string
		ledger  Ledger
		id      string
		want    Money
		wantErr error
	}{
		{
			name:    "Successful balance",
			ledger:  Ledger{book: map[string]Money{"id1": 725}},
			id:      "id1",
			want:    725,
			wantErr: nil,
		},
		{
			name:    "Missing account",
			ledger:  Ledger{book: map[string]Money{"id1": 725}},
			id:      "id2",
			want:    0,
			wantErr: ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.ledger.Balance(tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Balance(%s), got error %v, want error %v", tt.id, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Balance(%s), got %v, want %v", tt.id, got, tt.want)
			}
		})
	}
}

func TestLedger_Deposit(t *testing.T) {
	tests := []struct {
		name    string
		ledger  Ledger
		id      string
		amt     Money
		want    Ledger
		wantErr error
	}{
		{
			name:    "Successful deposit",
			ledger:  Ledger{book: map[string]Money{"id1": 1400}},
			id:      "id1",
			amt:     600,
			want:    Ledger{book: map[string]Money{"id1": 2000}, journal: []journalEntry{{external: true, to: "id1", amount: 600}}},
			wantErr: nil,
		},
		{
			name:    "Missing account",
			ledger:  Ledger{book: map[string]Money{"id1": 1400}},
			id:      "id2",
			amt:     600,
			want:    Ledger{book: map[string]Money{"id1": 1400}},
			wantErr: ErrNotFound,
		},
		{
			name:    "Negative amount",
			ledger:  Ledger{book: map[string]Money{"id1": 1400}},
			id:      "id1",
			amt:     -600,
			want:    Ledger{book: map[string]Money{"id1": 1400}},
			wantErr: ErrInvalidAmount,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.ledger.Deposit(tt.id, tt.amt)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Deposit(%s, %s), got error %v, want error %v", tt.id, tt.amt, err, tt.wantErr)
			}
			if !maps.Equal(tt.ledger.book, tt.want.book) || !slices.Equal(tt.ledger.journal, tt.want.journal) {
				t.Errorf("Deposit(%s, %s), got %v, want %v", tt.id, tt.amt, tt.ledger, tt.want)
			}
		})
	}
}

func TestLedger_Transfer(t *testing.T) {
	tests := []struct {
		name    string
		ledger  Ledger
		from    string
		to      string
		amt     Money
		want    Ledger
		wantErr error
	}{
		{
			name:    "Successful transfer",
			ledger:  Ledger{book: map[string]Money{"id1": 1400, "id2": 5000}},
			from:    "id1",
			to:      "id2",
			amt:     600,
			want:    Ledger{book: map[string]Money{"id1": 800, "id2": 5600}, journal: []journalEntry{{from: "id1", to: "id2", amount: 600}}},
			wantErr: nil,
		},
		{
			name:    "Missing sender",
			ledger:  Ledger{book: map[string]Money{"id1": 1400, "id2": 5000}},
			from:    "id3",
			to:      "id2",
			amt:     600,
			want:    Ledger{book: map[string]Money{"id1": 1400, "id2": 5000}},
			wantErr: ErrNotFound,
		},
		{
			name:    "Missing receiver",
			ledger:  Ledger{book: map[string]Money{"id1": 1400, "id2": 5000}},
			from:    "id1",
			to:      "id3",
			amt:     600,
			want:    Ledger{book: map[string]Money{"id1": 1400, "id2": 5000}},
			wantErr: ErrNotFound,
		},
		{
			name:    "Self-send",
			ledger:  Ledger{book: map[string]Money{"id1": 1400, "id2": 5000}},
			from:    "id1",
			to:      "id1",
			amt:     600,
			want:    Ledger{book: map[string]Money{"id1": 1400, "id2": 5000}},
			wantErr: nil,
		},
		{
			name:    "Zero amount",
			ledger:  Ledger{book: map[string]Money{"id1": 1400, "id2": 5000}},
			from:    "id1",
			to:      "id2",
			amt:     0,
			want:    Ledger{book: map[string]Money{"id1": 1400, "id2": 5000}},
			wantErr: nil,
		},
		{
			name:    "Receiver error",
			ledger:  Ledger{book: map[string]Money{"id1": math.MaxInt64, "id2": math.MaxInt64}},
			from:    "id1",
			to:      "id2",
			amt:     1600,
			want:    Ledger{book: map[string]Money{"id1": math.MaxInt64, "id2": math.MaxInt64}},
			wantErr: ErrInvalidAmount,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.ledger.Transfer(tt.from, tt.to, tt.amt)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Transfer(%s, %s, %s), got error %v, want error %v", tt.from, tt.to, tt.amt, err, tt.wantErr)
			}
			if !maps.Equal(tt.ledger.book, tt.want.book) || !slices.Equal(tt.ledger.journal, tt.want.journal) {
				t.Errorf("Transfer(%s, %s, %s), got %v, want %v", tt.from, tt.to, tt.amt, tt.ledger, tt.want)
			}
		})
	}
}

func TestLedger_Transfer_Insufficient(t *testing.T) {
	ledger := Ledger{book: map[string]Money{"id1": 1400, "id2": 5000}}
	wantErr := InsufficientFundsError{ID: "id1", Balance: 1400, Needed: 1600}
	err := ledger.Transfer("id1", "id2", 1600)
	if senderErr, ok := errors.AsType[*InsufficientFundsError](err); !ok || *senderErr != wantErr {
		t.Fatalf("Transfer(id1, id2, 1600), got error %v, want error %v", err, wantErr)
	}
}

type miniWriter struct {
	buf []byte
	pos int
}

var errWrite = errors.New("write error")

func (w *miniWriter) Write(p []byte) (n int, err error) {
	if w.pos+len(p) > len(w.buf) {
		return 0, errWrite
	}
	copy(w.buf[w.pos:], p)
	w.pos += len(p)
	return len(p), nil
}

func TestLedger_WriteStatement(t *testing.T) {
	tests := []struct {
		name    string
		ledger  Ledger
		id      string
		writer  *miniWriter
		wantErr error
		content string
	}{
		{
			name: "Successful write",
			ledger: Ledger{
				book: map[string]Money{"id1": 800, "id2": 5600},
				journal: []journalEntry{
					{from: "", to: "id2", amount: 5000, external: true},
					{from: "", to: "id1", amount: 1400, external: true},
					{from: "id1", to: "id2", amount: 600},
				},
			},
			id:      "id1",
			writer:  &miniWriter{buf: make([]byte, 256)},
			wantErr: nil,
			content: `ext | Counterparty                             |    Amount    |
----+------------------------------------------+--------------|
*   |                                          |        14.00 |
    | id2                                      |        -6.00 |
`,
		},
		{
			name: "Failed write",
			ledger: Ledger{
				book: map[string]Money{"id1": 800, "id2": 5600},
				journal: []journalEntry{
					{from: "", to: "id2", amount: 5000, external: true},
					{from: "", to: "id1", amount: 1400, external: true},
					{from: "id1", to: "id2", amount: 600},
				},
			},
			id:      "id1",
			writer:  &miniWriter{buf: make([]byte, 255)},
			wantErr: errWrite,
			content: `ext | Counterparty                             |    Amount    |
----+------------------------------------------+--------------|
*   |                                          |        14.00 |
`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.ledger.WriteStatement(tt.writer, tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("WriteStatement(%s), got error %v, want error %v", tt.id, err, tt.wantErr)
			}
			if string(tt.writer.buf[:tt.writer.pos]) != tt.content {
				t.Errorf("WriteStatement(%s), got:\n%v, want:\n%v", tt.id, string(tt.writer.buf[:tt.writer.pos]), tt.content)
			}
		})
	}
}
