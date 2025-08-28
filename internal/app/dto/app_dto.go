package dto

import "database/sql"

type AppDTO struct {
	Name  string         `json:"name"`
	Link  string         `json:"link"`
	Icon  sql.NullString `json:"icon"`
	Color sql.NullString `json:"color"`
}
