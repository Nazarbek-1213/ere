package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, falling back to system environment variables")
	}
	db := os.Getenv("POSTGRESQL")
	database, err := sql.Open("pgx", db)
	if err != nil {
		log.Fatal("baza ulashda kamchilik")
	}
	defer database.Close()

	if err := database.Ping(); err != nil {
		log.Fatal("trouble in db connection")
	}
	query, err := os.ReadFile("migrations/001_db.up.sql")
	if err != nil {
		log.Fatal("bazani oqishda xatolik")
	}
	if _, err = database.Exec(string(query)); err != nil {
		log.Fatal("miigratsiya xatosi")
	}
	fmt.Println("ulandi")

}
