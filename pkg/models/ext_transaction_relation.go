package models

// ExtTransactionRelationType represents the type of a custom transaction relation
type ExtTransactionRelationType byte

// Custom transaction relation types
const (
	EXT_TRANSACTION_RELATION_TYPE_REIMBURSEMENT ExtTransactionRelationType = 1
	EXT_TRANSACTION_RELATION_TYPE_TRANSFER_FEE  ExtTransactionRelationType = 2
)

// ExtTransactionRelation represents a relation between two transactions custom data
type ExtTransactionRelation struct {
	RelationId           int64                      `xorm:"PK"`
	Uid                  int64                      `xorm:"UNIQUE(UQE_ext_transaction_relation_uid_type_transaction) UNIQUE(UQE_ext_transaction_relation_uid_type_related_transaction) NOT NULL"`
	Type                 ExtTransactionRelationType `xorm:"UNIQUE(UQE_ext_transaction_relation_uid_type_transaction) UNIQUE(UQE_ext_transaction_relation_uid_type_related_transaction) NOT NULL"`
	TransactionId        int64                      `xorm:"UNIQUE(UQE_ext_transaction_relation_uid_type_transaction) NOT NULL"`
	RelatedTransactionId int64                      `xorm:"UNIQUE(UQE_ext_transaction_relation_uid_type_related_transaction) NOT NULL"`
	CreatedUnixTime      int64
}

// TransactionReimbursementInfoResponse represents the relation between an expense and its reimbursement income
type TransactionReimbursementInfoResponse struct {
	ExpenseTransactionId int64 `json:"expenseTransactionId,string"`
	ExpenseAccountId     int64 `json:"expenseAccountId,string"`
	ExpenseCategoryId    int64 `json:"expenseCategoryId,string"`
	ExpenseAmount        int64 `json:"expenseAmount"`
	ExpenseTime          int64 `json:"expenseTime"`
	IncomeTransactionId  int64 `json:"incomeTransactionId,string"`
	IncomeAccountId      int64 `json:"incomeAccountId,string"`
	IncomeCategoryId     int64 `json:"incomeCategoryId,string"`
	IncomeAmount         int64 `json:"incomeAmount"`
	IncomeTime           int64 `json:"incomeTime"`
}

// TransactionTransferFeeInfoResponse represents the relation between a transfer and its fee expense
type TransactionTransferFeeInfoResponse struct {
	TransferTransactionId int64 `json:"transferTransactionId,string"`
	FeeTransactionId      int64 `json:"feeTransactionId,string"`
	FeeAccountId          int64 `json:"feeAccountId,string"`
	FeeCategoryId         int64 `json:"feeCategoryId,string"`
	FeeAmount             int64 `json:"feeAmount"`
}
