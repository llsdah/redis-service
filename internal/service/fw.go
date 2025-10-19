package service

import (
	"context"
	"errors"
	"redis-service/internal/model"
	"redis-service/internal/repository"
)

type FwService struct {
	store repository.Fw
}

func NewFwService(store repository.Fw) *FwService {
	return &FwService{
		store: store,
	}
}

// 별도 세션관리
func (s *FwService) FwSetSession(ctx context.Context, data model.FwData) error {

	if data.Value == "" {
		return errors.New("need to fw value")
	}

	return s.store.FwSetSession(ctx, data.Value)
}

func (s *FwService) FwDeleteSession(ctx context.Context, data model.FwData) error {
	if data.Value == "" {
		return errors.New("need to fw Value")
	}

	return s.store.FwDeleteSession(ctx, data.Value)
}

// 별도 캐시관리
func (s *FwService) FwCreateCache(ctx context.Context, key string) error {
	return s.store.FwSetSession(ctx, key)
}

func (s *FwService) FwDeleteCache(ctx context.Context, key string) error {
	return s.store.FwDeleteSession(ctx, key)
}
