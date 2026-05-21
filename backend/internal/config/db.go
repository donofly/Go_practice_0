package config

import (
	"log"
	"time"

	"strategy-backend/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDB 初始化 postgreSQL 連線
func InitDB(dsn string) *gorm.DB {
	var db *gorm.DB
	var err error

	for i := 1; i <= 5; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info), 
		})
		if err == nil {
			break
		}
		log.Printf("【資料庫】連接失敗，正在進行第 %d 次重試... 錯誤: %v", i, err)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		log.Fatalf("【資料庫】無法連線至 PostgreSQL: %v", err)
	}

	log.Println("【資料庫】PostgreSQL 連線成功！")

	log.Println("【資料庫】正在執行 AutoMigrate...")
	err = db.AutoMigrate(&model.User{}, &model.Strategy{})
	if err != nil {
		log.Fatalf("【資料庫】AutoMigrate 失敗: %v", err)
	}
	log.Println("【資料庫】資料表同步成功！")

	return db
}