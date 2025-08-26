//go:generate mockgen -source=interactive.go -package=repomocks -destination=../mocks/interactive_mockgen.go Interactive

package repository

import (
	"context"
	"github.com/webook-project-go/webook-interactive/domain"
	"github.com/webook-project-go/webook-interactive/repository/cache"
	"github.com/webook-project-go/webook-interactive/repository/dao"
	"github.com/webook-project-go/webook-pkgs/logger"
)

type Interactive interface {
	IncrReadCnt(ctx context.Context, biz string, bizID int64) error
	IncrLikeCnt(ctx context.Context, biz string, bizID int64, uid int64) error
	BatchIncrRead(ctx context.Context, biz string, bizIds []int64) error
	GetInteractive(ctx context.Context, biz string, bizID int64) (domain.Interactive, error)
}

type interactive struct {
	Dao   dao.InteractiveDao
	Cache cache.InteractiveCache
	l     logger.Logger
}

func NewInteractiveRepository(d dao.InteractiveDao, c cache.InteractiveCache, l logger.Logger) Interactive {
	return &interactive{
		Dao:   d,
		Cache: c,
		l:     l,
	}
}

func (i *interactive) IncrReadCnt(ctx context.Context, biz string, bizID int64) error {

	err := i.Dao.IncrReadCnt(ctx, biz, bizID)
	if err != nil {
		return err
	}
	err = i.Cache.IncrReadCNT(ctx, biz, bizID)
	if err != nil {
		i.l.Error("increment read cnt cache failed", logger.Error(err))
	}
	return nil
}

func (i *interactive) IncrLikeCnt(ctx context.Context, biz string, bizID int64, uid int64) error {
	err := i.Dao.IncrLikeCnt(ctx, biz, bizID, uid)
	if err != nil {
		return err
	}
	err = i.Cache.IncrLikeCNT(ctx, biz, bizID)
	if err != nil {
		i.l.Error("increment like cnt cache failed", logger.Error(err))
	}
	return nil
}
func (i *interactive) BatchIncrRead(ctx context.Context, biz string, bizIds []int64) error {
	return i.Dao.BatchIncrRead(ctx, biz, bizIds)
}

func (i *interactive) GetInteractive(ctx context.Context, biz string, bizID int64) (domain.Interactive, error) {
	data, err := i.Dao.GetInteractive(ctx, biz, bizID)
	if err != nil {
		return domain.Interactive{}, err
	}
	return dao.InteractiveToDomain(data), nil
}
