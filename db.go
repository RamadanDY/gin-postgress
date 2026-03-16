package main

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5"
)


var DB *pgx.Conn

func ConnectDB () {
	conn, err := pgx.Connect(context.Background(),"postgres://postgres:1234@localhost:5432/myapp")
		if err != nil {
		log.Fatal("Unable to connect to database:", err)
	}

	DB = conn
	log.Println("Connected to PostgreSQL")

}