package dao

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"db/model"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

// ① GoプログラムからMySQLへ接続
var db *sql.DB

// init関数はmain関数の実行前に自動実行される
func init() {
	// ①-1
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Error loading env target")
	}
// DB接続のための準備
    mysqlUser := os.Getenv("MYSQL_USER")
    mysqlPwd := os.Getenv("MYSQL_PWD")
    mysqlHost := os.Getenv("MYSQL_HOST")
    mysqlDatabase := os.Getenv("MYSQL_DATABASE")

    connStr := fmt.Sprintf("%s:%s@%s/%s", mysqlUser, mysqlPwd, mysqlHost, mysqlDatabase)
    db, err := sql.Open("mysql", connStr)
	if err != nil {
		log.Fatalf("fail: sql.Open, %v\n", err)
	}
	// ①-3
	if err := db.Ping(); err != nil {
		log.Fatalf("fail: db.Ping, %v\n", err)
	}
}

// ③ Ctrl+CでHTTPサーバー停止時にDBをクローズする
func CloseDBWithSysCall() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		s := <-sig
		log.Printf("received syscall, %v", s)

		if err := db.Close(); err != nil {
			log.Fatal(err)
		}
		log.Printf("success: db.Close()")
		os.Exit(0)
	}()
}

// User検索
func SearchUsersByName(name string) ([]model.User, error) {
	// ②-2
	rows, err := db.Query("SELECT id, name, age FROM user WHERE name = ?", name)
	if err != nil {
		log.Printf("fail: db.Query, %v\n", err)
		return nil, err
	}
	defer rows.Close()

	// ②-3
	users := make([]model.User, 0)
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.Id, &u.Name, &u.Age); err != nil {
			log.Printf("fail: rows.Scan, %v\n", err)
			return nil, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		log.Printf("fail: rows.Err, %v\n", err)
		return nil, err
	}

	return users, nil
}

// User登録
func InsertUser(u model.User) error {
	tx, err := db.Begin()
	if err != nil {
		log.Printf("fail: db.Begin, %v\n", err)
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec("INSERT INTO user(id, name, age) VALUES(?, ?, ?)", u.Id, u.Name, u.Age)
	if err != nil {
		log.Printf("fail: db.Exec, %v\n", err)
		return err
	}
	if err := tx.Commit(); err != nil {
		log.Printf("fail: db.Commit, %v\n", err)
		return err
	}
	return nil
}
