package main

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, error := sql.Open("sqlite3", "db.sqlite")
	if error != nil {
		panic(error)
	}
	defer db.Close()

	sqlStmt := `
	create table if not exists foo (id integer not null primary key, name text);
	`

	_, err := db.Exec(sqlStmt)
	if err != nil {
		panic(err)
	}
	fmt.Printf("db %v", db.Stats())
}

type server struct{}

func (s server) ServeHTTP() {
}
