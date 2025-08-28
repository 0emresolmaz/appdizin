package domain

import "database/sql"

type App struct {
	Name  string         `json:"name"`
	Link  string         `json:"link"`
	Icon  sql.NullString `json:"icon"`
	Color sql.NullString `json:"color"`
}
