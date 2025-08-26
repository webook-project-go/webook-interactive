//go:generate mockgen -source=interactive.go -package=svcmocks -destination=../mocks/interactive_mockgen.go Interactive
package service

import (
	"context"
	"github.com/webook-project-go/webook-interactive/domain"
	"github.com/webook-project-go/webook-interactive/repository"
)

type Interactive interface {
	GetInteractive(ctx context.Context, biz string, bizID int64) (domain.Interactive, error)
	IncrReadCnt(ctx context.Context, biz string, bizID int64) error
	IncrLikeCnt(ctx context.Context, biz string, bizID, uid int64) error
}
type interactive struct {
	repo repository.Interactive
}

func NewInteractiveService(repo repository.Interactive) Interactive {
	return &interactive{
		repo: repo,
	}
}

func (i *interactive) IncrReadCnt(ctx context.Context, biz string, bizID int64) error {
	return i.repo.IncrReadCnt(ctx, biz, bizID)
}

func (i *interactive) IncrLikeCnt(ctx context.Context, biz string, bizID, uid int64) error {
	return i.repo.IncrLikeCnt(ctx, biz, bizID, uid)
}

func (i *interactive) GetInteractive(ctx context.Context, biz string, bizID int64) (domain.Interactive, error) {
	return i.repo.GetInteractive(ctx, biz, bizID)
}
