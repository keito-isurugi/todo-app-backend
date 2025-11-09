package database

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

// TransactionManager はトランザクション管理を提供
type TransactionManager struct {
	db *gorm.DB
}

// NewTransactionManager は新しいTransactionManagerを作成
func NewTransactionManager(db *gorm.DB) *TransactionManager {
	return &TransactionManager{
		db: db,
	}
}

// Transaction はトランザクション内で関数を実行
// エラーが発生した場合は自動的にロールバック、成功した場合はコミット
func (tm *TransactionManager) Transaction(ctx context.Context, fn func(tx *gorm.DB) error) error {
	// トランザクション開始
	tx := tm.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}

	// パニック時のロールバック処理
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r) // パニックを再度発生させる
		}
	}()

	// 処理実行
	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback().Error; rbErr != nil {
			return fmt.Errorf("failed to rollback transaction (original error: %v): %w", err, rbErr)
		}
		return err
	}

	// コミット
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetDB はデータベースインスタンスを取得
func (tm *TransactionManager) GetDB() *gorm.DB {
	return tm.db
}
