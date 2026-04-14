package ledger_test

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"needit/internal/ledger/app"
	"needit/internal/ledger/domain"
	"needit/internal/ledger/infra/memory"
)

func TestPostBalancedTransactionSuccess(t *testing.T) {
	repo := memory.NewTransactionRepository()
	service := app.NewLedgerService(repo)
	ctx := context.Background()

	transactionID := "tx-001"
	_, err := service.CreateDraft(ctx, app.CreateDraftCommand{
		ID:   transactionID,
		Date: time.Date(2026, 4, 14, 0, 0, 0, 0, time.UTC),
		Note: "Lunch",
	})
	if err != nil {
		t.Fatalf("create draft failed: %v", err)
	}

	err = service.AddPosting(ctx, app.AddPostingCommand{
		TransactionID: transactionID,
		AccountID:     "expense-food",
		Side:          domain.SideDebit,
		Amount:        decimal.NewFromInt(30),
	})
	if err != nil {
		t.Fatalf("add debit posting failed: %v", err)
	}

	err = service.AddPosting(ctx, app.AddPostingCommand{
		TransactionID: transactionID,
		AccountID:     "asset-bank-boc",
		Side:          domain.SideCredit,
		Amount:        decimal.NewFromInt(30),
	})
	if err != nil {
		t.Fatalf("add credit posting failed: %v", err)
	}

	err = service.PostTransaction(ctx, transactionID)
	if err != nil {
		t.Fatalf("post transaction failed: %v", err)
	}

	transaction, err := repo.FindByID(ctx, transactionID)
	if err != nil {
		t.Fatalf("find transaction failed: %v", err)
	}

	if transaction.Status != domain.StatusPosted {
		t.Fatalf("expected status %s, got %s", domain.StatusPosted, transaction.Status)
	}
}

func TestPostUnbalancedTransactionFails(t *testing.T) {
	repo := memory.NewTransactionRepository()
	service := app.NewLedgerService(repo)
	ctx := context.Background()

	transactionID := "tx-002"
	_, err := service.CreateDraft(ctx, app.CreateDraftCommand{
		ID:   transactionID,
		Date: time.Date(2026, 4, 14, 0, 0, 0, 0, time.UTC),
		Note: "Unbalanced",
	})
	if err != nil {
		t.Fatalf("create draft failed: %v", err)
	}

	err = service.AddPosting(ctx, app.AddPostingCommand{
		TransactionID: transactionID,
		AccountID:     "expense-food",
		Side:          domain.SideDebit,
		Amount:        decimal.NewFromInt(30),
	})
	if err != nil {
		t.Fatalf("add debit posting failed: %v", err)
	}

	err = service.AddPosting(ctx, app.AddPostingCommand{
		TransactionID: transactionID,
		AccountID:     "asset-bank-boc",
		Side:          domain.SideCredit,
		Amount:        decimal.NewFromInt(20),
	})
	if err != nil {
		t.Fatalf("add credit posting failed: %v", err)
	}

	err = service.PostTransaction(ctx, transactionID)
	if err == nil {
		t.Fatal("expected unbalanced transaction error, got nil")
	}

	if err != domain.ErrUnbalancedTransaction {
		t.Fatalf("expected %v, got %v", domain.ErrUnbalancedTransaction, err)
	}
}

func TestCannotAddPostingAfterPost(t *testing.T) {
	repo := memory.NewTransactionRepository()
	service := app.NewLedgerService(repo)
	ctx := context.Background()

	transactionID := "tx-003"
	_, err := service.CreateDraft(ctx, app.CreateDraftCommand{
		ID:   transactionID,
		Date: time.Date(2026, 4, 14, 0, 0, 0, 0, time.UTC),
		Note: "No mutate after post",
	})
	if err != nil {
		t.Fatalf("create draft failed: %v", err)
	}

	_ = service.AddPosting(ctx, app.AddPostingCommand{
		TransactionID: transactionID,
		AccountID:     "expense-food",
		Side:          domain.SideDebit,
		Amount:        decimal.NewFromInt(30),
	})
	_ = service.AddPosting(ctx, app.AddPostingCommand{
		TransactionID: transactionID,
		AccountID:     "asset-bank-boc",
		Side:          domain.SideCredit,
		Amount:        decimal.NewFromInt(30),
	})
	_ = service.PostTransaction(ctx, transactionID)

	err = service.AddPosting(ctx, app.AddPostingCommand{
		TransactionID: transactionID,
		AccountID:     "expense-other",
		Side:          domain.SideDebit,
		Amount:        decimal.NewFromInt(1),
	})
	if err == nil {
		t.Fatal("expected error when adding posting to posted transaction")
	}

	if err != domain.ErrCannotModifyPostedTransaction {
		t.Fatalf("expected %v, got %v", domain.ErrCannotModifyPostedTransaction, err)
	}
}
