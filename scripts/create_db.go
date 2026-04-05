package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	_ "gorm.io/driver/mysql" // imports go-sql-driver invisibly, but let's use the explicit standard one since it's cleaner in pure sql
	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "root:password@tcp(127.0.0.1:3306)/go_batch?charset=utf8mb4&parseTime=True&loc=Local"
	}

	dbName := "go_batch"
	
	// We strip out the database target temporarily so we can connect directly to the MySQL host engine
	baseDsn := strings.Replace(dsn, "/"+dbName, "/", 1)
	
	fmt.Println("Connecting to host database instance to create configuration...")

	db, err := sql.Open("mysql", baseDsn)
	if err != nil {
		log.Fatalf("❌ Failed to connect to MySQL server: %v", err)
	}
	defer db.Close()

	_, err = db.Exec("CREATE DATABASE IF NOT EXISTS " + dbName)
	if err != nil {
		log.Fatalf("❌ Failed to execute create database script: %v", err)
	}

	fmt.Printf("✅ Database '%s' successfully created or already exists!\n", dbName)
}
