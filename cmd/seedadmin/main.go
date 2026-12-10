// seedadmin creates the first admin account (admin / admin123). Run once:
//
//	go run ./cmd/seedadmin
package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "root:@tcp(127.0.0.1:3306)/db_school?parseTime=true&charset=utf8mb4"
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	_, err = db.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, 'admin')", "admin", string(hash))
	if me, ok := err.(*mysql.MySQLError); ok && me.Number == 1062 {
		fmt.Println("Admin account already exists. Nothing to do.")
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Admin account created. Username: admin, Password: admin123")
}
