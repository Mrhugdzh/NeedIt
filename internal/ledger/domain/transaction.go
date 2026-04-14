package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type TransactionStatus string

const (
	StatusDraft  TransactionStatus = "draft"
	StatusPosted TransactionStatus = "posted"
	StatusVoid   TransactionStatus = "void"
)

type Transaction struct {
	ID       string
	Date     time.Time
	Note     string
	Status   TransactionStatus
	Postings []Posting
}

// NewTransaction 创建一个新的交易实例，初始状态为草稿（draft）。如果提供的ID为空，则返回错误。
func NewTransaction(id string, txnDate time.Time, note string) (*Transaction, error) {
	if id == "" {
		return nil, ErrEmptyTransactionID
	}

	return &Transaction{
		ID:       id,
		Date:     txnDate,
		Note:     note,
		Status:   StatusDraft,
		Postings: make([]Posting, 0),
	}, nil
}

// AddPosting 向交易中添加一个新的过账项。只有当交易处于草稿状态时才允许添加过账项
func (transaction *Transaction) AddPosting(posting Posting) error {
	if transaction.Status != StatusDraft {
		return ErrCannotModifyPostedTransaction
	}

	if posting.AccountID == "" {
		return ErrEmptyAccountID
	}

	if posting.Amount.LessThanOrEqual(decimal.Zero) {
		return ErrInvalidAmount
	}

	if posting.Side != SideDebit && posting.Side != SideCredit {
		return ErrInvalidSide
	}

	transaction.Postings = append(transaction.Postings, posting)
	return nil
}

// ValidateBalance 验证交易的借贷是否平衡
func (transaction *Transaction) ValidateBalance() error {
	if len(transaction.Postings) < 2 {
		return ErrInsufficientPostings
	}

	debitSum := decimal.Zero
	creditSum := decimal.Zero

	for _, posting := range transaction.Postings {
		switch posting.Side {
		case SideDebit:
			debitSum = debitSum.Add(posting.Amount)
		case SideCredit:
			creditSum = creditSum.Add(posting.Amount)
		default:
			return ErrInvalidSide
		}
	}

	if !debitSum.Equal(creditSum) {
		return ErrUnbalancedTransaction
	}

	return nil
}

// Post 将交易状态从草稿（draft）更改为已过账（posted）。在过账之前，必须确保交易的借贷平衡
func (transaction *Transaction) Post() error {
	if transaction.Status != StatusDraft {
		return ErrInvalidTransactionState
	}

	if err := transaction.ValidateBalance(); err != nil {
		return err
	}

	transaction.Status = StatusPosted
	return nil
}

// Void 将交易状态更改为作废（void）。只有当交易处于草稿状态时才允许作废
func (transaction *Transaction) Void() error {
	if transaction.Status != StatusDraft {
		return ErrInvalidTransactionState
	}

	transaction.Status = StatusVoid
	return nil
}