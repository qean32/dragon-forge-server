package service

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	complited "dragonforge/gen/api/complited"
	"dragonforge/pkg/repository"
)

type ComplitedServer struct {
	complited.UnimplementedComplitedServiceServer
	repo repository.ComplitedRepository
}

func NewComplitedServer(repo repository.ComplitedRepository) *ComplitedServer {
	return &ComplitedServer{repo: repo}
}

func (s *ComplitedServer) Create(ctx context.Context, req *complited.CreateRequest) (*complited.ComplitedAttributePattern, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is nil")
	}

	out, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty complited attribute pattern response")
	}
	return out, nil
}

func (s *ComplitedServer) Get(ctx context.Context, req *complited.GetRequest) (*complited.ComplitedAttributePattern, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.Get(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.NotFound, "complited attribute pattern not found")
	}
	return out, nil
}

func (s *ComplitedServer) GetList(ctx context.Context, req *complited.GetListRequest) (*complited.GetListResponse, error) {
	if req == nil {
		req = &complited.GetListRequest{}
	}

	out, err := s.repo.GetList(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty complited attribute patterns response")
	}
	return out, nil
}

func (s *ComplitedServer) Update(ctx context.Context, req *complited.UpdateRequest) (*complited.ComplitedAttributePattern, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.Update(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty complited attribute pattern response")
	}
	return out, nil
}

func (s *ComplitedServer) Delete(ctx context.Context, req *complited.DeleteRequest) (*emptypb.Empty, error) {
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
