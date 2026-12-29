package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTransactionRelationInfoResponseOmitEmpty(t *testing.T) {
	response := &TransactionInfoResponse{
		Id:              1,
		SourceAccountId: 2,
		SourceAmount:    100,
		Editable:        true,
	}

	actualValue, err := json.Marshal(response)
	require.NoError(t, err)

	var actualMap map[string]any
	require.NoError(t, json.Unmarshal(actualValue, &actualMap))
	assert.NotContains(t, actualMap, "reimbursement")
	assert.NotContains(t, actualMap, "transferFee")
}

func TestTransactionReimbursementInfoResponse(t *testing.T) {
	response := &TransactionInfoResponse{
		Id:              1,
		SourceAccountId: 2,
		SourceAmount:    100,
		Editable:        true,
		Reimbursement: &TransactionReimbursementInfoResponse{
			ExpenseTransactionId: 1,
			ExpenseAccountId:     2,
			ExpenseCategoryId:    3,
			ExpenseAmount:        100,
			ExpenseTime:          1700000000,
			IncomeTransactionId:  4,
			IncomeAccountId:      5,
			IncomeCategoryId:     6,
			IncomeAmount:         120,
			IncomeTime:           1700000001,
		},
	}

	actualValue, err := json.Marshal(response)
	require.NoError(t, err)

	var actualMap map[string]any
	require.NoError(t, json.Unmarshal(actualValue, &actualMap))
	reimbursement, ok := actualMap["reimbursement"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "1", reimbursement["expenseTransactionId"])
	assert.Equal(t, "4", reimbursement["incomeTransactionId"])
	assert.Equal(t, float64(120), reimbursement["incomeAmount"])
}

func TestTransactionTransferFeeInfoResponse(t *testing.T) {
	response := &TransactionInfoResponse{
		Id:              1,
		SourceAccountId: 2,
		SourceAmount:    100,
		Editable:        true,
		TransferFee: &TransactionTransferFeeInfoResponse{
			TransferTransactionId: 1,
			FeeTransactionId:      7,
			FeeAccountId:          2,
			FeeCategoryId:         8,
			FeeAmount:             2,
		},
	}

	actualValue, err := json.Marshal(response)
	require.NoError(t, err)

	var actualMap map[string]any
	require.NoError(t, json.Unmarshal(actualValue, &actualMap))
	transferFee, ok := actualMap["transferFee"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "7", transferFee["feeTransactionId"])
	assert.Equal(t, float64(2), transferFee["feeAmount"])
}

func TestTransactionCreateRequestWithOptionalRelationFields(t *testing.T) {
	request := &TransactionCreateRequest{}
	err := json.Unmarshal([]byte(`{"type":2,"reimbursementExpenseId":"123","transferFeeCategoryId":"456"}`), request)
	require.NoError(t, err)
	assert.Equal(t, int64(123), request.ReimbursementExpenseId)
	assert.Equal(t, int64(456), request.TransferFeeCategoryId)

	requestWithoutFields := &TransactionCreateRequest{}
	err = json.Unmarshal([]byte(`{"type":2}`), requestWithoutFields)
	require.NoError(t, err)
	assert.Equal(t, int64(0), requestWithoutFields.ReimbursementExpenseId)
	assert.Equal(t, int64(0), requestWithoutFields.TransferFeeCategoryId)
}
