package service

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	tag "dragonforge/gen/api/tag"
	"dragonforge/pkg/repository"
)

type TagServer struct {
	tag.UnimplementedTagServiceServer
	repo repository.TagRepository
}

func NewTagServer(repo repository.TagRepository) *TagServer {
	return &TagServer{repo: repo}
}

func (s *TagServer) Create(ctx context.Context, req *tag.CreateRequest) (*tag.Tag, error) {
	if req == nil || req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name required")
	}

	out, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty tag response")
	}
	return out, nil
}

func (s *TagServer) GetList(ctx context.Context, req *tag.GetListRequest) (*tag.GetListResponse, error) {
	if req == nil {
		req = &tag.GetListRequest{}
	}

	out, err := s.repo.GetList(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty tags response")
	}
	return out, nil
}

func (s *TagServer) Delete(ctx context.Context, req *tag.DeleteRequest) (*emptypb.Empty, error) {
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
