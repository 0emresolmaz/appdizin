package ports

import (
	"uygulamadizini/internal/app/dto"
	"uygulamadizini/internal/domain"
)

type IAppService interface {
	GetAllApps() ([]domain.App, error)
	GetAppByName(name string) ([]domain.App, error)
	RegisterNewApp(dto dto.AppDTO) error // iş kuralı
	UpdateApp(dto dto.AppDTO) error
	DeleteApp(name string) error
}
