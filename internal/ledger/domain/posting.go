package domain

import "github.com/shopspring/decimal"

type Side string

const (
	SideDebit  Side = "debit"
	SideCredit Side = "credit"
)

type Posting struct {
	AccountID string // 账户ID，不能为空
	Side      Side // 借贷方向，必须是"debit"或"credit"
	Amount    decimal.Decimal 	// 金额，必须是正数
}