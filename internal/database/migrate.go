package database

import (
	"api-profile/internal/models"

	"gorm.io/gorm"
)

// MigrateDB ทำการสร้าง table ใน DB (auto migrate)
func MigrateDB(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.User{}, // เพิ่ม table อื่นๆ ถ้ามี
	)
}
