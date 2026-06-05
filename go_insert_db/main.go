package main

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"fmt"
	"go_insert_db/config"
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

// 引数を検証し、入力ファイルパスを返す。
func parseArgs() (string, error) {
	// 引数が1つだけ渡されているか確認する。
	if len(os.Args) != 2 {
		return "", fmt.Errorf("Usage: go run main.go <input-file-path>")
	}
	// 入力ファイルパスを返す。
	return os.Args[1], nil
}

// 設定された DSN を使って PostgreSQL に接続する。
func openDB() (*sql.DB, error) {
	// PostgreSQL ドライバと接続情報を設定する。
	cfg := config.Load()
	driver := "postgres"
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)
	// DB 接続を開始する。
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}
	return db, nil
}

// processLogFile は入力ファイルを1行ずつ読み込み、JSONログを解析し、
// トランザクション内にユーザレコードを挿入します。
func processLogFile(inputFilePath string, tx *sql.Tx) error {
	// 入力ファイルを開く。
	inputFile, err := os.Open(inputFilePath)
	if err != nil {
		return err
	}
	defer inputFile.Close()

	const insertUserQuery = `INSERT INTO users(age, name, role) VALUES ($1, $2, $3);`
	// 1行ずつスキャンして JSON をパースする。
	scanner := bufio.NewScanner(inputFile)
	for scanner.Scan() {
		var entry LogEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			return err
		}
		// 解析したユーザ情報をトランザクション内で挿入する。
		if _, err := tx.Exec(insertUserQuery, entry.User.Age, entry.User.Name, entry.User.Role); err != nil {
			return err
		}
	}
	// スキャナのエラーを返す。
	return scanner.Err()
}

// トランザクション内で fn を実行し、
// fn が nil を返せばコミット、それ以外ならロールバックします。
func withTransaction(db *sql.DB, fn func(*sql.Tx) error) error {
	// トランザクションを開始する。
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	// panic 発生時はロールバックして再度 panic する。
	defer func() {
		if recovered := recover(); recovered != nil {
			_ = tx.Rollback()
			panic(recovered)
		}
	}()

	// 関数を実行し、エラーがあればロールバックする。
	if err := fn(tx); err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			return rollbackErr
		}
		return err
	}
	// 正常終了ならコミットする。
	return tx.Commit()
}

func main() {
	inputFilePath, parseErr := parseArgs()
	if parseErr != nil {
		log.Fatalf("invalid arguments: %v", parseErr)
	}

	db, openDBErr := openDB()
	if openDBErr != nil {
		log.Fatalf("failed to open database: %v", openDBErr)
	}
	defer db.Close()

	// トランザクションを実行してログファイルを処理する。
	if err := withTransaction(db, func(tx *sql.Tx) error {
		return processLogFile(inputFilePath, tx)
	}); err != nil {
		log.Fatalf("transaction failed: %v", err)
	}
}
