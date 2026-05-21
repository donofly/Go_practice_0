package repository

import (
	"strings"
	"strategy-backend/internal/model"

	"gorm.io/gorm"
)

type StrategyRepository struct {
	db *gorm.DB
}

func NewStrategyRepository(db *gorm.DB) *StrategyRepository {
	return &StrategyRepository{db: db}
}

// 建立策略
func (r *StrategyRepository) Create(strategy *model.Strategy) error {
	return r.db.Create(strategy).Error
}

// 單筆查詢
func (r *StrategyRepository) GetByID(id uint64, userID uint64) (*model.Strategy, error) {
	var strategy model.Strategy
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&strategy).Error
	if err != nil {
		return nil, err
	}
	return &strategy, nil
}

//列表查詢
func (r *StrategyRepository) List(userID uint64, page, pageSize int, keyword, status, sort string) ([]model.Strategy, int64, error) {
	var list []model.Strategy
	var total int64


	query := r.db.Model(&model.Strategy{}).Where("user_id = ?", userID)

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if keyword != "" {
		lowerKeyword := "%" + strings.ToLower(keyword) + "%"
		query = query.Where("LOWER(name) LIKE ? OR LOWER(symbol) LIKE ?", lowerKeyword, lowerKeyword)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	orderClause := "created_at DESC" 
	if sort != "" {
		if strings.HasPrefix(sort, "-") {
			orderClause = strings.TrimPrefix(sort, "-") + " DESC"
		} else {
			orderClause = sort + " ASC"
		}
	}
	query = query.Order(orderClause)

	offset := (page - 1) * pageSize
	err := query.Limit(pageSize).Offset(offset).Find(&list).Error

	return list, total, err
}

func (r *StrategyRepository) Update(strategy *model.Strategy) error {
	return r.db.Save(strategy).Error
}

//軟刪除
func (r *StrategyRepository) Delete(id uint64, userID uint64) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Strategy{}).Error
}