package service

import (
	"strategy-backend/internal/model"
	"strategy-backend/internal/repository"
)

type StrategyService struct {
	repo *repository.StrategyRepository
}

func NewStrategyService(repo *repository.StrategyRepository) *StrategyService {
	return &StrategyService{repo: repo}
}

func (s *StrategyService) CreateStrategy(strategy *model.Strategy) error {
	return s.repo.Create(strategy)
}

func (s *StrategyService) GetStrategyByID(id uint64, userID uint64) (*model.Strategy, error) {
	return s.repo.GetByID(id, userID)
}

func (s *StrategyService) ListStrategies(userID uint64, page, pageSize int, keyword, status, sort string) ([]model.Strategy, int64, error) {
	return s.repo.List(userID, page, pageSize, keyword, status, sort)
}

func (s *StrategyService) UpdateStrategy(id uint64, userID uint64, name, symbol, status, desc string) (*model.Strategy, error) {
	// 1. 防禦性檢查：先確認這筆策略存在且屬於該 user
	existing, err := s.repo.GetByID(id, userID)
	if err != nil {
		return nil, err
	}

	// 2. 進行全量更新賦值
	existing.Name = name
	existing.Symbol = symbol
	existing.Status = status
	existing.Description = desc

	if err := s.repo.Update(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *StrategyService) DeleteStrategy(id uint64, userID uint64) error {
	// 先檢查是否存在
	_, err := s.repo.GetByID(id, userID)
	if err != nil {
		return err
	}
	return s.repo.Delete(id, userID)
}