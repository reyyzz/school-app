package main

import (
	"database/sql"
	"errors"
	"log"
	"os"

	"github.com/go-sql-driver/mysql"
)

var db *sql.DB

// connectDB opens the pool and checks the connection. XAMPP default: root, no password.
// Override with the DB_DSN environment variable, e.g. user:pass@tcp(127.0.0.1:3306)/db_school
func connectDB() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "root:@tcp(127.0.0.1:3306)/db_school?parseTime=true&charset=utf8mb4"
	}
	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal("cannot reach MySQL (is XAMPP running and db_school imported?): ", err)
	}
}

// Major is one row of the majors table.
type Major struct {
	ID   int
	Name string
}

func listMajors() ([]Major, error) {
	rows, err := db.Query("SELECT id, name FROM majors ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Major
	for rows.Next() {
		var m Major
		if err := rows.Scan(&m.ID, &m.Name); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

// mysqlErrNo returns the MySQL error number (1062 duplicate, 1452 foreign key) or 0.
func mysqlErrNo(err error) int {
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		return int(me.Number)
	}
	return 0
}

// saveError turns a database error into friendly text for the user.
func saveError(err error) string {
	switch mysqlErrNo(err) {
	case 1452:
		return "That major does not exist." // FOREIGN KEY failed
	case 1062:
		return "That value is already in use." // UNIQUE failed
	}
	log.Println(err)
	return "Could not save the data."
}
