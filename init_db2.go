package main

import (
	"database/sql"
	_ "modernc.org/sqlite"
)

func main() {
	db, _ := sql.Open("sqlite", "scheduler.db")
	defer db.Close()
	db.Exec(`CREATE TABLE IF NOT EXISTS scheduler(
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        date CHAR(8) NOT NULL DEFAULT "",
        title VARCHAR NOT NULL,
        comment TEXT NOT NULL,
        repeat VARCHAR NOT NULL
    );`)
}
