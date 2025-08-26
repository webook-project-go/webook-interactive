package dao

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

const (
	columnReadCount  = "read_cnt"
	columnLikeCount  = "like_cnt"
	columnUpdateTime = "utime"
	columnBiz        = "biz"
	columnBizID      = "biz_id"
	columnStatus     = "status"
	readCountIncr    = "read_cnt + 1"
	likeCountIncr    = "like_cnt + 1"
)

type InteractiveDao interface {
	IncrReadCnt(ctx context.Context, biz string, bizID int64) error
	IncrLikeCnt(ctx context.Context, biz string, bizID int64, uid int64) error
	BatchIncrRead(ctx context.Context, biz string, aids []int64) error
	GetInteractive(ctx context.Context, biz string, bizID int64) (Interactive, error)
}

type interactive struct {
	db *gorm.DB
}

func (i *interactive) GetInteractive(ctx context.Context, biz string, bizID int64) (Interactive, error) {
	var res Interactive
	err := i.db.WithContext(ctx).Model(&Interactive{}).Where("biz = ? AND biz_id = ?", biz, bizID).First(&res).Error
	if err != nil {
		return Interactive{}, err
	}
	return res, nil
}

func NewInterActiveDao(db *gorm.DB) InteractiveDao {
	return &interactive{
		db: db,
	}
}
func (i *interactive) IncrReadCnt(ctx context.Context, biz string, bizID int64) error {
	now := time.Now().UnixMilli()
	err := i.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: columnBizID},
			{Name: columnBiz},
		},
		DoUpdates: clause.Assignments(map[string]any{
			columnReadCount:  gorm.Expr(readCountIncr),
			columnUpdateTime: now,
		}),
	}).Create(&Interactive{
		Biz:     biz,
		BizID:   bizID,
		ReadCNT: 1,
		Ctime:   now,
		Utime:   now,
	}).Error
	return err
}

func (i *interactive) IncrLikeCnt(ctx context.Context, biz string, bizID int64, uid int64) error {
	now := time.Now().UnixMilli()
	err := i.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		shouldIncrementInteractive := false
		var likeInfo LikeInfo
		err := tx.Select("status").
			Where("user_id = ? and biz = ? and biz_id = ?", uid, biz, bizID).
			Take(&likeInfo).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				err = tx.Create(&LikeInfo{
					UserID: uid,
					Biz:    biz,
					BizID:  bizID,
					Status: 1,
					Utime:  now,
					Ctime:  now,
				}).Error
				if err != nil {
					return err
				}
				shouldIncrementInteractive = true
			} else {
				return err
			}
		} else if likeInfo.Status == 1 {
			return nil
		} else {
			err = tx.Model(&LikeInfo{}).Where("user_id = ? and biz = ? and biz_id = ?", uid, biz, bizID).
				Updates(map[string]any{
					columnUpdateTime: now,
					columnStatus:     1,
				}).Error
			if err != nil {
				return err
			}
			shouldIncrementInteractive = true
		}
		if shouldIncrementInteractive {
			err = tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{
					{Name: columnBizID},
					{Name: columnBiz},
				},
				DoUpdates: clause.Assignments(map[string]interface{}{
					columnUpdateTime: now,
					columnLikeCount:  gorm.Expr(likeCountIncr),
				}),
			}).Create(&Interactive{
				Biz:     biz,
				BizID:   bizID,
				LikeCNT: 1,
				Utime:   now,
				Ctime:   now,
			}).Error
			if err != nil {
				return err
			}
		}
		return nil
	})
	return err
}

func (i *interactive) BatchIncrRead(ctx context.Context, biz string, bizIds []int64) error {
	err := i.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txd := NewInterActiveDao(tx)
		for _, bizID := range bizIds {
			err := txd.IncrReadCnt(ctx, biz, bizID)
			if err != nil {
				return err
			}
		}
		return nil
	})
	return err
}
