package services

import (
	"time"

	"gorm.io/gorm"
)

type ReportService struct {
	db *gorm.DB
}

func NewReportService(db *gorm.DB) *ReportService { return &ReportService{db: db} }

// Sales between from-to, returns simple aggregated rows
func (s *ReportService) MonthlySales(from, to time.Time) ([]map[string]interface{}, error) {
	rows, err := s.db.Raw(`
		SELECT date_trunc('month', created_at) AS month, SUM(total) AS total_sales, COUNT(id) AS orders_count
		FROM orders WHERE created_at BETWEEN ? AND ? GROUP BY month ORDER BY month DESC
	`, from, to).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []map[string]interface{}
	for rows.Next() {
		var month time.Time
		var total float64
		var count int
		rows.Scan(&month, &total, &count)
		results = append(results, map[string]interface{}{
			"month": month,
			"total": total,
			"count": count,
		})
	}
	return results, nil
}
