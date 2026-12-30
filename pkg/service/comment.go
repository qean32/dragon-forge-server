package service

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	comment "dragonforge/gen/api/comment"
	"dragonforge/pkg/repository"
)

type CommentServer struct {
	comment.UnimplementedCommentServiceServer
	repo repository.CommentRepository
}

func NewCommentServer(repo repository.CommentRepository) *CommentServer {
	return &CommentServer{repo: repo}
}

func (s *CommentServer) Create(ctx context.Context, req *comment.CreateRequest) (*comment.Comment, error) {
	if req == nil || req.GetCardId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "card_id required")
	}

	out, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty comment response")
	}
	return out, nil
}

func (s *CommentServer) Delete(ctx context.Context, req *comment.DeleteRequest) (*emptypb.Empty, error) {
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
