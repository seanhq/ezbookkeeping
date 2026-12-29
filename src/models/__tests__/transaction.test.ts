import { describe, expect, it } from 'vitest';

import { TransactionType } from '@/core/transaction.ts';

import { Transaction, type TransactionInfoResponse } from '@/models/transaction.ts';

function createTransfer(): Transaction {
    const transaction = Transaction.createNewTransaction(TransactionType.Transfer, 1700000000, 'UTC', 0);
    transaction.sourceAccountId = '1';
    transaction.destinationAccountId = '2';
    transaction.sourceAmount = 10000;
    transaction.destinationAmount = 9800;
    transaction.setCategoryId('3');

    return transaction;
}

describe('Transaction transfer fee', () => {
    it('adds the linked fee to the source amount only once', () => {
        const transaction = createTransfer();
        transaction.transferFee = {
            transferTransactionId: '1',
            feeTransactionId: '4',
            feeAccountId: '1',
            feeCategoryId: '5',
            feeAmount: 200
        };
        transaction.transferFeeCategoryId = '5';

        expect(transaction.getDisplaySourceAmount()).toBe(10200);

        transaction.applyTransferFeeToSourceAmount();
        transaction.applyTransferFeeToSourceAmount();

        expect(transaction.sourceAmount).toBe(10200);
        expect(transaction.getDisplaySourceAmount()).toBe(10200);
    });

    it('does not add a fee to a non-transfer transaction', () => {
        const transaction = Transaction.createNewTransaction(TransactionType.Expense, 1700000000, 'UTC', 0);
        transaction.sourceAmount = 10000;
        transaction.transferFee = {
            transferTransactionId: '1',
            feeTransactionId: '4',
            feeAccountId: '1',
            feeCategoryId: '5',
            feeAmount: 200
        };

        transaction.applyTransferFeeToSourceAmount();

        expect(transaction.sourceAmount).toBe(10000);
        expect(transaction.getDisplaySourceAmount()).toBe(10000);
    });

    it('clears linked transaction metadata without removing the transfer fee category', () => {
        const transaction = createTransfer();
        transaction.transferFee = {
            transferTransactionId: transaction.id,
            feeTransactionId: '4',
            feeAccountId: '1',
            feeCategoryId: '5',
            feeAmount: 200
        };
        transaction.transferFeeCategoryId = '5';
        transaction.reimbursementExpenseId = '6';

        transaction.clearLinkedTransactions();

        expect(transaction.transferFee).toBeUndefined();
        expect(transaction.reimbursement).toBeUndefined();
        expect(transaction.reimbursementExpenseId).toBe('');
        expect(transaction.transferFeeCategoryId).toBe('5');
    });
});

describe('Transaction requests', () => {
    it('includes reimbursement and transfer fee fields in create requests', () => {
        const transaction = createTransfer();
        transaction.transferFeeCategoryId = '5';
        transaction.reimbursementExpenseId = '6';

        const request = transaction.toCreateRequest('session');

        expect(request.transferFeeCategoryId).toBe('5');
        expect(request.reimbursementExpenseId).toBe('6');
    });

    it('omits transfer fee fields for non-transfer create requests', () => {
        const transaction = Transaction.createNewTransaction(TransactionType.Income, 1700000000, 'UTC', 0);
        transaction.transferFeeCategoryId = '5';

        const request = transaction.toCreateRequest('session');

        expect(request.transferFeeCategoryId).toBeUndefined();
    });
});

describe('Transaction.of relations', () => {
    it('copies linked relation metadata from a transaction response', () => {
        const response: TransactionInfoResponse = {
            id: '1',
            timeSequenceId: '1',
            type: TransactionType.Transfer,
            categoryId: '3',
            time: 1700000000,
            utcOffset: 0,
            sourceAccountId: '2',
            destinationAccountId: '3',
            sourceAmount: 10000,
            destinationAmount: 9800,
            hideAmount: false,
            tagIds: [],
            comment: '',
            editable: true,
            transferFee: {
                transferTransactionId: '1',
                feeTransactionId: '4',
                feeAccountId: '2',
                feeCategoryId: '5',
                feeAmount: 200
            }
        } as unknown as TransactionInfoResponse;

        const transaction = Transaction.of(response);

        expect(transaction.transferFee?.feeTransactionId).toBe('4');
        expect(transaction.transferFeeCategoryId).toBe('5');
    });

    it('preserves an already applied transfer fee when cloning', () => {
        const original = createTransfer();
        original.transferFee = {
            transferTransactionId: '1',
            feeTransactionId: '4',
            feeAccountId: '1',
            feeCategoryId: '5',
            feeAmount: 200
        };
        original.applyTransferFeeToSourceAmount();

        const clone = Transaction.of(original);

        expect(clone.sourceAmount).toBe(10200);
        expect(clone.transferFeeIncludedInSourceAmount).toBe(true);
    });
});
