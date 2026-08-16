package service

import "personal-finance-api/internal/model"

type categoryIndex struct {
	entries map[string][]model.Transaction
}

func newCategoryIndex() *categoryIndex {
	return &categoryIndex{entries: make(map[string][]model.Transaction)}
}

func (s *Service) indexTransactions(items []model.Transaction) {
	for _, item := range items {
		s.categoryIndex.entries[item.Category] = append(s.categoryIndex.entries[item.Category], item)
	}
}
