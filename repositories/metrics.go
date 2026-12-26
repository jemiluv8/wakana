package repositories

import "gorm.io/gorm"

type MetricsRepository struct {
	DB *gorm.DB
}

func NewMetricsRepository(db *gorm.DB) *MetricsRepository {
	return &MetricsRepository{DB: db}
}

func (srv *MetricsRepository) GetDatabaseSize() (int64, error) {
	var size int64
	err := srv.DB.Raw("SELECT pg_database_size(current_database())").Scan(&size).Error
	return size, err
}
