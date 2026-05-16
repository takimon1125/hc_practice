package main

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"log"
	"os"

	_ "github.com/lib/pq"
)

type LogEntry struct {
	User User `json:"user"`
}

type User struct {
	Age  int    `json:"age"`
	Name string `json:"name"`
	Role string `json:"role"`
}

func openDatabase() (*sql.DB, error) {
	driver := "postgres"
	connStr := "host=127.0.0.1 port=5432 user=user password=password dbname=mydb sslmode=disable"
	db, err := sql.Open(driver, connStr)
	if err != nil {
		return nil, err
	}
	return db, nil
}

func main() {
	args := os.Args
	if len(args) != 2 {
		log.Fatalln("Please provide exactly one argument")
	}

	inputFilePath := args[1]
	inputFile, err := os.Open(inputFilePath)
	if err != nil {
		log.Fatalln(err)
	}
	defer inputFile.Close()

	scanner := bufio.NewScanner(inputFile)

	db, err := openDatabase()
	if err != nil {
		log.Fatalln(err)
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				log.Fatalln(rollbackErr)
			}
		}
	}()

	const insertUserQuery = `INSERT INTO users(age, name, role) VALUES ($1, $2, $3);`

	for scanner.Scan() {
		var entry LogEntry
		if unmarshalErr := json.Unmarshal(scanner.Bytes(), &entry); unmarshalErr != nil {
			log.Fatalln(unmarshalErr)
		}

		if _, execErr := tx.Exec(insertUserQuery, entry.User.Age, entry.User.Name, entry.User.Role); execErr != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				log.Fatalf("transaction rollback error: %v", rollbackErr)
			}
			log.Fatalf("transaction error: %v", execErr)
		}
	}

	if scanErr := scanner.Err(); scanErr != nil {
		log.Fatalf("scanner error: %v", scanErr)
	}

	if commitErr := tx.Commit(); commitErr != nil {
		log.Fatalf("transaction commit error: %v", commitErr)
	}
}
