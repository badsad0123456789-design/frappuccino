package config

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
)

func InitDB() (*sql.DB, error) {
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost"
	} // по умолчанию для локального запуска

	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "5432"
	}

	user := os.Getenv("DB_USER")
	if user == "" {
		user = "postgres"
	} // или твой пользователь (например, "latte")

	password := os.Getenv("DB_PASSWORD")
	if password == "" {
		password = "admin"
	} // ПОСТАВЬ СВОЙ ПАРОЛЬ ОТ POSTGRES

	dbname := os.Getenv("DB_NAME")
	if dbname == "" {
		dbname = "frappuccino"
	}

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

// Example: How to use transactions in Go
// tx, err := db.Begin()
// if err != nil {
//     return nil, err
// }
// defer tx.Rollback() // Will be ignored if tx.Commit() succeeds
//
// _, err = tx.Exec("INSERT ...")
// if err != nil {
//     return err
// }
//
// if err = tx.Commit(); err != nil {
//     return err
// }

// Example: How to query rows
// rows, err := db.Query("SELECT id, name FROM menu_items")
// if err != nil {
//     return nil, err
// }
// defer rows.Close()
//
// var items []MenuItem
// for rows.Next() {
//     var item MenuItem
//     if err := rows.Scan(&item.ID, &item.Name); err != nil {
//         return nil, err
//     }
//     items = append(items, item)
// }
//
// if err = rows.Err(); err != nil {
//     return nil, err
// }

// Example: How to work with JSONB
// var customization map[string]interface{}
// var jsonData []byte
// err := row.Scan(&jsonData)
// if err != nil {
//     return err
// }
// if err = json.Unmarshal(jsonData, &customization); err != nil {
//     return err
// }

// Storing JSON:
// jsonData, err := json.Marshal(customization)
// if err != nil {
//     return err
// }
// _, err = db.Exec("INSERT INTO ... VALUES ($1)", jsonData)
