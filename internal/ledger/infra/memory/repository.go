package memory

import (
	"context"
	"sync"

	"needit/internal/ledger/app"
	"needit/internal/ledger/domain"
)

type TransactionRepository struct {
	mutex sync.RWMutex
	store map[string]domain.Transaction
}

func NewTransactionRepository() *TransactionRepository {
	return &TransactionRepository{store: make(map[string]domain.Transaction)}
}

func (repository *TransactionRepository) Save(_ context.Context, transaction *domain.Transaction) error {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()

	repository.store[transaction.ID] = cloneTransaction(*transaction)
	return nil
}

func (repository *TransactionRepository) FindByID(_ context.Context, id string) (*domain.Transaction, error) {
	repository.mutex.RLock()
	defer repository.mutex.RUnlock()

	transaction, ok := repository.store[id]
	if !ok {
		return nil, app.ErrTransactionNotFound
	}

	cloned := cloneTransaction(transaction)
	return &cloned, nil
}

func cloneTransaction(transaction domain.Transaction) domain.Transaction {
	copiedPostings := make([]domain.Posting, len(transaction.Postings))
	copy(copiedPostings, transaction.Postings)
	transaction.Postings = copiedPostings
	return transaction
}
