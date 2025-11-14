package db

import (
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

var DB *sql.DB

func InitDB() error {
	_ = godotenv.Load() // игнорируем, если .env нет

	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD") // ← DB_PASS, не DB_PASSWORD!
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB_NAME")

	log.Printf("🔧 Подключение: %s@%s:%s/%s", user, host, port, name)

	// 🔐 Экранируем пароль на случай спецсимволов
	escapedPass := url.QueryEscape(pass)

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		user, escapedPass, host, port, name)

	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("не удалось открыть: %w", err)
	}

	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(5)
	DB.SetConnMaxLifetime(0)

	if err = DB.Ping(); err != nil {
		DB.Close()
		return fmt.Errorf("не пингуется: %w", err)
	}

	log.Println("✅ Успешно подключились к MySQL!")
	return nil
}
