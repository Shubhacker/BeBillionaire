package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB
var err error

// jRDGztCewLpj2ZRwYFIKOP5ZTf4VPYVVc8fB0n7JQs8 - graph

type DBSecret struct {
	Host     string
	Port     string
	USER     string
	PASSWORD string
	DBNAME   string
}

func GetDBConfig() DBSecret {
	var DB DBSecret
	DB.Host = os.Getenv("DB_HOST")
	DB.DBNAME = os.Getenv("DB_NAME")
	DB.PASSWORD = os.Getenv("DB_PASS")
	DB.Port = os.Getenv("DB_PORT")
	DB.USER = os.Getenv("DB_USER")

	return DB
}

func ConnectDB() *sql.DB {
	fmt.Println("Connecting to SQL...")
	DBValue := GetDBConfig()
	connString := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		DBValue.Host, DBValue.Port, DBValue.USER, DBValue.PASSWORD, DBValue.DBNAME,
	)
	DB, err = sql.Open("postgres", connString)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Database connected successfully !...")
	return DB
	// defer DB.Close()     no need I guess
}
