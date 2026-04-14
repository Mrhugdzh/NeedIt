package app

import (
	"context"
	"errors"

	"needit/internal/ledger/domain"
)

var ErrTransactionNotFound = errors.New("transaction not found")

// TransactionRepository 定义了交易数据的持久化接口，提供保存和查询交易的方法。
type TransactionRepository interface {
	Save(ctx context.Context, transaction *domain.Transaction) error
	FindByID(ctx context.Context, id string) (*domain.Transaction, error)
}
