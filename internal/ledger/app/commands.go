package app

import (
	"time"

	"github.com/shopspring/decimal"
	"needit/internal/ledger/domain"
)

type CreateDraftCommand struct {
	ID   string
	Date time.Time
	Note string
}

type AddPostingCommand struct {
	TransactionID string
	AccountID     string
	Side          domain.Side
	Amount        decimal.Decimal
}
