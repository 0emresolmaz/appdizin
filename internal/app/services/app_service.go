package services

import (
	"uygulamadizini/internal/app/dto"
	"uygulamadizini/internal/app/ports"
	"uygulamadizini/internal/domain"
)

type AppService struct {
	appRepo ports.IAppRepository
}

func NewAppService(appRepo ports.IAppRepository) *AppService {
	return &AppService{
		appRepo: appRepo,
	}
}

func (s *AppService) GetAllApps() ([]domain.App, error) {
	return s.appRepo.FindAll()
}

func (s *AppService) GetAppByName(name string) ([]domain.App, error) {
	return s.appRepo.FindByName(name)
}

func (s *AppService) RegisterNewApp(dto dto.AppDTO) error {
	app := &domain.App{Name: dto.Name, Link: dto.Link, Icon: dto.Icon, Color: dto.Color}
	return s.appRepo.Create(*app)
}

func (s *AppService) UpdateApp(dto dto.AppDTO) error {
	app := &domain.App{Name: dto.Name, Link: dto.Link, Icon: dto.Icon, Color: dto.Color}
	return s.appRepo.Update(*app)
}

func (s *AppService) DeleteApp(name string) error {
	return s.appRepo.Delete(name)
}
