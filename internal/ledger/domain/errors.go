package domain

import "errors"

var (
	ErrEmptyTransactionID         = errors.New("transaction id is required")
	ErrEmptyAccountID             = errors.New("account id is required")
	ErrInvalidAmount              = errors.New("posting amount must be greater than zero")
	ErrInvalidSide                = errors.New("posting side must be debit or credit")
	ErrInsufficientPostings       = errors.New("transaction must have at least two postings")
	ErrUnbalancedTransaction      = errors.New("transaction debits and credits are not balanced")
	ErrInvalidTransactionState    = errors.New("invalid transaction state")
	ErrCannotModifyPostedTransaction = errors.New("cannot modify non-draft transaction")
)
