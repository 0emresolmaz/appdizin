package postgresql

import (
	"database/sql"
	"uygulamadizini/internal/app/ports"
	app "uygulamadizini/internal/domain"
)

type AppRepository struct {
	db *sql.DB
}

func NewAppRepository(db *sql.DB) ports.IAppRepository {
	return &AppRepository{db: db}
}

func (r *AppRepository) FindAll() ([]app.App, error) {
	rows, err := r.db.Query("SELECT name, link, icon, color FROM apps")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []app.App
	for rows.Next() {
		var a app.App
		if err := rows.Scan(&a.Name, &a.Link, &a.Icon, &a.Color); err != nil {
			return nil, err
		}
		apps = append(apps, a)
	}
	return apps, nil
}

func (r *AppRepository) FindByName(name string) ([]app.App, error) {
	rows, err := r.db.Query("SELECT name, link, icon, color FROM apps WHERE LOWER(name) LIKE '%' || LOWER($1) || '%' ORDER BY name DESC", name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []app.App
	for rows.Next() {
		var a app.App
		if err := rows.Scan(&a.Name, &a.Link, &a.Icon, &a.Color); err != nil {
			return nil, err
		}
		apps = append(apps, a)
	}
	return apps, nil
}

// Create inserts a new app into the database.
func (r *AppRepository) Create(a app.App) error {
	_, err := r.db.Exec("INSERT INTO apps (name, link, icon, color) VALUES ($1, $2, $3, $4)", a.Name, a.Link, a.Icon, a.Color)
	if err != nil {
		return err
	}

	return nil
}

// Delete implements ports.IAppRepository.
func (r *AppRepository) Delete(name string) error {
	_, err := r.db.Exec("DELETE FROM apps WHERE name=$1", name)
	if err != nil {
		return err
	}

	return nil
}

// Update implements ports.IAppRepository.
func (r *AppRepository) Update(app app.App) error {
	_, err := r.db.Exec("UPDATE apps SET name=$1, link=$2, icon=$3, color=$4 where name=$1", app.Name, app.Link, app.Icon, app.Color)
	if err != nil {
		return err
	}

	return nil
}
