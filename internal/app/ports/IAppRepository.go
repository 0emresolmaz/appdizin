package ports

import (
	app "uygulamadizini/internal/domain" // Adjust the import path as needed
)

type IAppRepository interface {
	FindAll() ([]app.App, error)
	FindByName(name string) ([]app.App, error)
	Create(app app.App) error
	Update(app app.App) error
	Delete(name string) error
}
