package services

import (
	"time"

	"xorm.io/builder"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// GetTransactionRelationsByTransactionIds returns all custom relations that contain any of the given transactions
func (s *TransactionService) GetTransactionRelationsByTransactionIds(c core.Context, uid int64, transactionIds []int64) ([]*models.ExtTransactionRelation, error) {
	if uid <= 0 {
		return nil, errs.ErrUserIdInvalid
	}

	uniqueTransactionIds := utils.ToUniqueInt64Slice(transactionIds)

	if len(uniqueTransactionIds) < 1 {
		return nil, nil
	}

	relations := make([]*models.ExtTransactionRelation, 0, len(uniqueTransactionIds))
	err := s.UserDataDB(uid).NewSession(c).
		Where("uid=?", uid).
		And(builder.Or(
			builder.In("transaction_id", uniqueTransactionIds),
			builder.In("related_transaction_id", uniqueTransactionIds),
		)).
		Find(&relations)

	if err != nil {
		return nil, err
	}

	return relations, nil
}

func (s *TransactionService) getExtTransactionRelationByTransactionId(sess datastore.DatabaseSession, uid int64, relationType models.ExtTransactionRelationType, transactionId int64) (*models.ExtTransactionRelation, bool, error) {
	relation := &models.ExtTransactionRelation{}
	has, err := sess.Where("uid=? AND type=? AND transaction_id=?", uid, relationType, transactionId).Get(relation)

	if err != nil {
		return nil, false, err
	}

	return relation, has, nil
}

func (s *TransactionService) getExtTransactionRelationByRelatedTransactionId(sess datastore.DatabaseSession, uid int64, relationType models.ExtTransactionRelationType, relatedTransactionId int64) (*models.ExtTransactionRelation, bool, error) {
	relation := &models.ExtTransactionRelation{}
	has, err := sess.Where("uid=? AND type=? AND related_transaction_id=?", uid, relationType, relatedTransactionId).Get(relation)

	if err != nil {
		return nil, false, err
	}

	return relation, has, nil
}

func (s *TransactionService) getExtTransactionRelationByAnyTransactionId(sess datastore.DatabaseSession, uid int64, relationType models.ExtTransactionRelationType, transactionId int64) (*models.ExtTransactionRelation, bool, error) {
	relation := &models.ExtTransactionRelation{}
	has, err := sess.Where("uid=? AND type=? AND (transaction_id=? OR related_transaction_id=?)", uid, relationType, transactionId, transactionId).Get(relation)

	if err != nil {
		return nil, false, err
	}

	return relation, has, nil
}

func (s *TransactionService) validateReimbursementExpense(sess datastore.DatabaseSession, uid int64, expenseTransactionId int64) error {
	expenseTransaction := &models.Transaction{}
	has, err := sess.ID(expenseTransactionId).Where("uid=? AND deleted=?", uid, false).Get(expenseTransaction)

	if err != nil {
		return err
	} else if !has {
		return errs.ErrReimbursementExpenseNotFound
	}

	if expenseTransaction.Type != models.TRANSACTION_DB_TYPE_EXPENSE {
		return errs.ErrReimbursementExpenseMustBeExpense
	}

	_, exists, err := s.getExtTransactionRelationByTransactionId(sess, uid, models.EXT_TRANSACTION_RELATION_TYPE_REIMBURSEMENT, expenseTransactionId)

	if err != nil {
		return err
	} else if exists {
		return errs.ErrTransactionAlreadyReimbursed
	}

	return nil
}

func (s *TransactionService) createExtTransactionRelation(sess datastore.DatabaseSession, uid int64, relationType models.ExtTransactionRelationType, transactionId int64, relatedTransactionId int64, now int64) error {
	if now <= 0 {
		now = time.Now().Unix()
	}

	relationId := s.GenerateUuid(uuid.UUID_TYPE_TRANSACTION_RELATION)

	if relationId < 1 {
		return errs.ErrSystemIsBusy
	}

	relation := &models.ExtTransactionRelation{
		RelationId:           relationId,
		Uid:                  uid,
		Type:                 relationType,
		TransactionId:        transactionId,
		RelatedTransactionId: relatedTransactionId,
		CreatedUnixTime:      now,
	}

	_, err := sess.Insert(relation)
	return err
}

func (s *TransactionService) deleteExtTransactionRelationsByTransactionIds(sess datastore.DatabaseSession, uid int64, transactionIds []int64) error {
	uniqueTransactionIds := utils.ToUniqueInt64Slice(transactionIds)

	if len(uniqueTransactionIds) < 1 {
		return nil
	}

	_, err := sess.Where("uid=?", uid).
		And(builder.Or(
			builder.In("transaction_id", uniqueTransactionIds),
			builder.In("related_transaction_id", uniqueTransactionIds),
		)).
		Delete(&models.ExtTransactionRelation{})

	return err
}

func (s *TransactionService) deleteExtTransactionRelationsByTypeAndTransactionId(sess datastore.DatabaseSession, uid int64, relationType models.ExtTransactionRelationType, transactionId int64) error {
	_, err := sess.Where("uid=? AND type=? AND (transaction_id=? OR related_transaction_id=?)", uid, relationType, transactionId, transactionId).Delete(&models.ExtTransactionRelation{})
	return err
}

func (s *TransactionService) deleteAllExtTransactionRelations(sess datastore.DatabaseSession, uid int64) error {
	_, err := sess.Where("uid=?", uid).Delete(&models.ExtTransactionRelation{})
	return err
}
