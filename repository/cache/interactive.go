package cache

import (
	"context"
	_ "embed"
	"fmt"
	"github.com/redis/go-redis/v9"
)

//go:embed lua/incrfiled.lua
var luaIncrFiled string

type InteractiveCache interface {
	IncrReadCNT(ctx context.Context, biz string, bizID int64) error
	IncrLikeCNT(ctx context.Context, biz string, bizID int64) error
}

type interactiveCache struct {
	cmd redis.Cmdable
}

const (
	readFiled = "read_cnt"
	likeFiled = "like_cnt"
)

func NewInteractiveCache(cmd redis.Cmdable) InteractiveCache {
	return &interactiveCache{
		cmd: cmd,
	}
}
func (i *interactiveCache) IncrReadCNT(ctx context.Context, biz string, bizID int64) error {
	return i.cmd.Eval(ctx, luaIncrFiled, []string{i.key(biz, bizID)}, readFiled, 1).Err()

}
func (i *interactiveCache) IncrLikeCNT(ctx context.Context, biz string, bizID int64) error {
	return i.cmd.Eval(ctx, luaIncrFiled, []string{i.key(biz, bizID)}, likeFiled, 1).Err()
}
func (i *interactiveCache) key(biz string, bizID int64) string {
	return fmt.Sprintf("interactive:%s:%d", biz, bizID)
}
