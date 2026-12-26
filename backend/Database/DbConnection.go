package database

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Connect_Db() (*sql.DB, error) {

	//root:2707@tcp(localhost:3306)/catro?charset=utf8mb4&parseTime=True&loc=Local
	conc := os.Getenv("DB_CONNECTION")

	db, err := gorm.Open(mysql.Open(conc), &gorm.Config{})

	if err != nil {
		fmt.Println("connection err :", err)
		return nil, err
	}

	sqldb, err := db.DB()

	if err != nil {
		return nil, err
	}

	sqldb.SetMaxOpenConns(25)
	sqldb.SetMaxIdleConns(10)
	sqldb.SetConnMaxLifetime(5 * time.Minute)

	if err := sqldb.Ping(); err != nil {
		defer sqldb.Close()
		fmt.Println("sql err", err)
		return nil, err
	}

	return sqldb, nil
}

func Sign_Connection(){
	
}