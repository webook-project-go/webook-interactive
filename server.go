package main

import (
	"context"
	interactiveV1 "github.com/webook-project-go/webook-apis/gen/go/apis/interactive/v1"
	"github.com/webook-project-go/webook-interactive/service"
)

type Service struct {
	svc service.Interactive
	interactiveV1.UnimplementedInteractiveServiceServer
}

func NewService(svc service.Interactive) *Service {
	return &Service{
		svc: svc,
	}
}
func (s *Service) GetInteractive(ctx context.Context, request *interactiveV1.GetInteractiveRequest) (*interactiveV1.GetInteractiveResponse, error) {
	res, err := s.svc.GetInteractive(ctx, request.GetBiz(), request.GetBizId())
	if err != nil {
		return nil, err
	}
	return &interactiveV1.GetInteractiveResponse{
		Interactive: &interactiveV1.Interactive{
			Id:      res.ID,
			Biz:     res.Biz,
			BizId:   res.BizID,
			ReadCnt: res.ReadCNT,
			LikeCnt: res.LikeCNT,
		},
	}, nil
}

func (s *Service) IncrReadCnt(ctx context.Context, request *interactiveV1.IncrReadCntRequest) (*interactiveV1.IncrReadCntResponse, error) {
	err := s.svc.IncrReadCnt(ctx, request.GetBiz(), request.GetBizId())
	if err != nil {
		return nil, err
	}
	return &interactiveV1.IncrReadCntResponse{}, nil
}

func (s *Service) IncrLikeCnt(ctx context.Context, request *interactiveV1.IncrLikeCntRequest) (*interactiveV1.IncrLikeCntResponse, error) {
	err := s.svc.IncrLikeCnt(ctx, request.GetBiz(), request.GetBizId(), request.GetUid())
	if err != nil {
		return nil, err
	}
	return &interactiveV1.IncrLikeCntResponse{}, nil
}
