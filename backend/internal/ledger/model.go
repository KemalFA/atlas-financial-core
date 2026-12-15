package ledger

import (
	"time"
)

type LedgerTransaction struct {
	ID        string    `json:"id"`
	Types     string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

type LedgerEntry struct {
	ID            string `json:"id"`
	TransactionId string `json:"transaction_id"`
	AccountId     string `json:"account_id"`
	EntryTypes    string `json:"entry_type"`
	Amount        string `json:"amount"`
}
