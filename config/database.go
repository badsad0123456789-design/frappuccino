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