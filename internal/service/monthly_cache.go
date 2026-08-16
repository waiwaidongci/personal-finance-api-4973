package service

import "personal-finance-api/internal/model"

type monthlyCache struct {
	entries map[string]model.MonthlySummary
}

func newMonthlyCache() *monthlyCache {
	return &monthlyCache{entries: make(map[string]model.MonthlySummary)}
}

func (c *monthlyCache) get(month string) (model.MonthlySummary, bool) {
	summary, ok := c.entries[month]
	return summary, ok
}

func (c *monthlyCache) set(month string, summary model.MonthlySummary) {
	c.entries[month] = summary
}
