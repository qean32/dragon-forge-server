package service

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	attribute "dragonforge/gen/api/attribute"
	"dragonforge/pkg/repository"
)

type AttributeServer struct {
	attribute.UnimplementedAttributeServiceServer
	repo repository.AttributeRepository
}

func NewAttributeServer(repo repository.AttributeRepository) *AttributeServer {
	return &AttributeServer{repo: repo}
}

func (s *AttributeServer) Create(ctx context.Context, req *attribute.CreateRequest) (*attribute.Attribute, error) {
	if req == nil || req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name required")
	}
	if req.GetFormulaName() == "" {
		return nil, status.Error(codes.InvalidArgument, "formula_name required")
	}

	out, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty attribute response")
	}
	return out, nil
}

func (s *AttributeServer) Get(ctx context.Context, req *attribute.GetRequest) (*attribute.Attribute, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.Get(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.NotFound, "attribute not found")
	}
	return out, nil
}

func (s *AttributeServer) GetList(ctx context.Context, req *attribute.GetListRequest) (*attribute.GetListResponse, error) {
	if req == nil {
		req = &attribute.GetListRequest{}
	}

	out, err := s.repo.GetList(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty attributes response")
	}
	return out, nil
}

func (s *AttributeServer) Update(ctx context.Context, req *attribute.UpdateRequest) (*attribute.Attribute, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.Update(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty attribute response")
	}
	return out, nil
}

func (s *AttributeServer) Delete(ctx context.Context, req *attribute.DeleteRequest) (*emptypb.Empty, error) {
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

func (s *AttributeServer) CreatePattern(ctx context.Context, req *attribute.CreatePatternRequest) (*attribute.AttributePattern, error) {
	if req == nil || req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name required")
	}

	out, err := s.repo.CreatePattern(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty attribute pattern response")
	}
	return out, nil
}

func (s *AttributeServer) GetPattern(ctx context.Context, req *attribute.GetPatternRequest) (*attribute.AttributePattern, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.GetPattern(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.NotFound, "attribute pattern not found")
	}
	return out, nil
}

func (s *AttributeServer) GetPatternList(ctx context.Context, req *attribute.GetPatternListRequest) (*attribute.GetPatternListResponse, error) {
	if req == nil {
		req = &attribute.GetPatternListRequest{}
	}

	out, err := s.repo.GetPatternList(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty attribute patterns response")
	}
	return out, nil
}

func (s *AttributeServer) UpdatePattern(ctx context.Context, req *attribute.UpdatePatternRequest) (*attribute.AttributePattern, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.UpdatePattern(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty attribute pattern response")
	}
	return out, nil
}

func (s *AttributeServer) DeletePattern(ctx context.Context, req *attribute.DeletePatternRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.DeletePattern(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	if out == nil {
		out = &emptypb.Empty{}
	}
	return out, nil
}
