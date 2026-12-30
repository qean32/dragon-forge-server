package service

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	"dragonforge/gen/api/card"
	"dragonforge/pkg/repository"
)

type CardServer struct {
	card.UnimplementedCardServiceServer
	repo repository.CardRepository
}

func NewCardServer(repo repository.CardRepository) *CardServer {
	return &CardServer{repo: repo}
}

func (s *CardServer) Create(ctx context.Context, req *card.CreateRequest) (*card.Card, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is nil")
	}

	out, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty card response")
	}
	return out, nil
}

func (s *CardServer) Get(ctx context.Context, req *card.GetRequest) (*card.Card, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.Get(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.NotFound, "card not found")
	}
	return out, nil
}

func (s *CardServer) GetList(ctx context.Context, req *card.GetListRequest) (*card.GetListResponse, error) {
	if req == nil {
		req = &card.GetListRequest{}
	}

	out, err := s.repo.GetList(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty cards response")
	}
	return out, nil
}

func (s *CardServer) Update(ctx context.Context, req *card.UpdateRequest) (*card.Card, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.Update(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty card response")
	}
	return out, nil
}

func (s *CardServer) Delete(ctx context.Context, req *card.DeleteRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.Delete(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		out = &emptypb.Empty{}
	}
	return out, nil
}

func (s *CardServer) AddRelation(ctx context.Context, req *card.AddRelationRequest) (*card.Card, error) {
	out, err := s.repo.AddRelation(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	return out, nil
}
