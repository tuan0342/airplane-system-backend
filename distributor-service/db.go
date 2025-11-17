package main

import (
	"log"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

var DB *sqlx.DB

func InitDB() {
	var err error
	DB, err = sqlx.Connect("postgres",
		"host=postgres user=postgres password=postgres dbname=airplane sslmode=disable port=5432")
	if err != nil {
		log.Fatal(err)
	}

	schema := `
CREATE TABLE IF NOT EXISTS airplane_positions (
	id SERIAL PRIMARY KEY,
	airplane_id TEXT,
	lat DOUBLE PRECISION,
	lng DOUBLE PRECISION,
	altitude DOUBLE PRECISION,
	speed DOUBLE PRECISION,
	heading DOUBLE PRECISION,
	timestamp BIGINT,
	is_show BOOLEAN
);`
	DB.MustExec(schema)
}
