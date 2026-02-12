package config

import (
    "database/sql"
    "fmt"
    "os"
    _ "github.com/lib/pq"
)

func InitDB() (*sql.DB, error) {
    host := os.Getenv("DB_HOST")      // db
    port := os.Getenv("DB_PORT")      // 5432
    user := os.Getenv("DB_USER")      // latte
    password := os.Getenv("DB_PASSWORD") // latte
    dbname := os.Getenv("DB_NAME")    // frappuccino
    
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

tx, err := db.begin 
if err != nil {
	return nil 
}

_, err = tx.Exec("INSERT ...")
if err != nil {
	tx.Rollback()
	return err 
}

tx.Commit()

rows, _ := db.Query("SELECT id,name FROM menu_items")
defet rows.Close()

var items []MenuItem
for rows.Next() {
	var item MenuItem
	rows.Scan(&item.Id, & item.Name)
	items = append(items, item) 
}

var customization map[string]interface{}
var jsonData []byte 
row.Scan(&jsonData)
json.Unmarahal(jsonData, &customization)

jsonData, _ := json.Marshal(customization)
db.Exes("INSERT .... VALUES (%1)", jsonData)
}