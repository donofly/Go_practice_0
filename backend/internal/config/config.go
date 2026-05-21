package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port      string
	DBDSN     string
	JWTSecret string
}

func LoadConfig() *Config {

	if err := godotenv.Load(); err != nil {
		log.Println("提示：未找到 .env 檔案，將從系統環境變數讀取設定")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbDSN := os.Getenv("DB_DSN")
	if dbDSN == "" {
		// 預設一個符合本地開發的 DSN
		dbDSN = "postgres://app:app@localhost:5432/strategy_db?sslmode=disable"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "stranity_default_secret_key_2026"
	}

	return &Config{
		Port:      port,
		DBDSN:     dbDSN,
		JWTSecret: jwtSecret,
	}
}