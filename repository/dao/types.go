package dao

import "github.com/webook-project-go/webook-interactive/domain"

type Interactive struct {
	ID    int64  `gorm:"primaryKey,autoIncrement"`
	Biz   string `gorm:"uniqueIndex:idx_biz_bizID,priority:1;type:varchar(64)"`
	BizID int64  `gorm:"uniqueIndex:idx_biz_bizID, priority:2"`

	ReadCNT int64
	LikeCNT int64

	Utime int64
	Ctime int64
}

func (Interactive) TableName() string {
	return "interactives"
}

func InteractiveToDomain(i Interactive) domain.Interactive {
	return domain.Interactive{
		ID:    i.ID,
		Biz:   i.Biz,
		BizID: i.BizID,

		ReadCNT: i.ReadCNT,
		LikeCNT: i.LikeCNT,
	}
}

func InteractiveToEntity(i domain.Interactive) Interactive {
	return Interactive{
		ID:    i.ID,
		Biz:   i.Biz,
		BizID: i.BizID,

		ReadCNT: i.ReadCNT,
		LikeCNT: i.LikeCNT,
	}
}

type LikeInfo struct {
	ID     int64  `gorm:"primaryKey,autoIncrement"`
	UserID int64  `gorm:"uniqueIndex:idx_like_u_b_bid, priority:1"`
	Biz    string `gorm:"uniqueIndex:idx_like_u_b_bid, priority:2;type:varchar(64)"`
	BizID  int64  `gorm:"uniqueIndex:idx_like_u_b_bid, priority:3"`
	Status int    //  1 like, 0 haven't like
	Utime  int64
	Ctime  int64
}
