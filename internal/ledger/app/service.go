package app

import (
	"context"

	"needit/internal/ledger/domain"
)

// LedgerService 提供了处理交易相关业务逻辑的服务层接口
type LedgerService struct {
	repo TransactionRepository
}

// NewLedgerService 创建一个新的LedgerService实例
func NewLedgerService(repo TransactionRepository) *LedgerService {
	return &LedgerService{repo: repo}
}

// CreateDraft 创建一个新的交易草稿
func (service *LedgerService) CreateDraft(ctx context.Context, command CreateDraftCommand) (string, error) {
	transaction, err := domain.NewTransaction(command.ID, command.Date, command.Note)
	if err != nil {
		return "", err
	}

	if err := service.repo.Save(ctx, transaction); err != nil {
		return "", err
	}

	return transaction.ID, nil
}

// AddPosting 向指定的交易草稿中添加一个新的过账项
func (service *LedgerService) AddPosting(ctx context.Context, command AddPostingCommand) error {
	transaction, err := service.repo.FindByID(ctx, command.TransactionID)
	if err != nil {
		return err
	}

	if err := transaction.AddPosting(domain.Posting{
		AccountID: command.AccountID,
		Side:      command.Side,
		Amount:    command.Amount,
	}); err != nil {
		return err
	}

	return service.repo.Save(ctx, transaction)
}

// PostTransaction 将交易从草稿状态过账为已过账状态
func (service *LedgerService) PostTransaction(ctx context.Context, transactionID string) error {
	transaction, err := service.repo.FindByID(ctx, transactionID)
	if err != nil {
		return err
	}

	if err := transaction.Post(); err != nil {
		return err
	}

	return service.repo.Save(ctx, transaction)
}
