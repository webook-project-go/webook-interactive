package domain

type Interactive struct {
	ID    int64
	Biz   string
	BizID int64

	ReadCNT int64
	LikeCNT int64
}
