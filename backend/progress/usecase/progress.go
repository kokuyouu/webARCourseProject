package usecase

import (
	"context"
	"errors"

	"webar.local/backend/progress/domain"
)

var ErrUnknownStation = errors.New("unknown station")

type Repository interface {
	Get(context.Context, domain.PlayerID) (domain.Progress, error)
	Complete(context.Context, domain.PlayerID, domain.Station) (domain.Progress, error)
	Reset(context.Context, domain.PlayerID) error
}

type Service struct {
	repository Repository
}

func New(repository Repository) Service {
	return Service{repository: repository}
}

func (s Service) Get(ctx context.Context, player domain.PlayerID) (domain.Progress, error) {
	return s.repository.Get(ctx, player)
}

func (s Service) Complete(ctx context.Context, player domain.PlayerID, station domain.Station) (domain.Progress, error) {
	if !station.Valid() {
		return domain.Progress{}, ErrUnknownStation
	}
	return s.repository.Complete(ctx, player, station)
}

func (s Service) Reset(ctx context.Context, player domain.PlayerID) (domain.Progress, error) {
	if err := s.repository.Reset(ctx, player); err != nil {
		return domain.Progress{}, err
	}
	return domain.FromCompleted(nil), nil
}
