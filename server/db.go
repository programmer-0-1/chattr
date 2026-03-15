package main

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() {

	connStr := "host=postgres port=5432 user=postgres password=postgres dbname=chattr sslmode=disable"

	var err error

	for i := 0; i < 10; i++ {

		DB, err = sql.Open("postgres", connStr)
		if err != nil {
			log.Println("Waiting for postgres...")
			time.Sleep(2 * time.Second)
			continue
		}

		err = DB.Ping()
		if err == nil {
			log.Println("Connected to postgres")
			return
		}

		log.Println("Postgres not ready, retrying...")
		time.Sleep(2 * time.Second)
	}

	log.Fatal("Unable to reach postgres database:", err)
}
