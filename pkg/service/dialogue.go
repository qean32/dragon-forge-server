package service

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	pb "dragonforge/gen/api/dialogue"
	"dragonforge/pkg/repository"
)

type DialogueServer struct {
	pb.UnimplementedDialogueServiceServer
	repo repository.DialogueRepository
}

func NewDialogueServer(repo repository.DialogueRepository) *DialogueServer {
	return &DialogueServer{repo: repo}
}

func (s *DialogueServer) Create(ctx context.Context, req *pb.Details) (*pb.Dialogue, error) {
	result, err := s.repo.Create(ctx, req)
	return result, rpcError(err)
}

func (s *DialogueServer) Get(ctx context.Context, req *pb.GetRequest) (*pb.Dialogue, error) {
	result, err := s.repo.Get(ctx, req)
	return result, rpcError(err)
}

func (s *DialogueServer) GetList(ctx context.Context, req *pb.GetListRequest) (*pb.GetListResponse, error) {
	result, err := s.repo.GetList(ctx, req)
	return result, rpcError(err)
}

func (s *DialogueServer) Update(ctx context.Context, req *pb.UpdateRequest) (*pb.Dialogue, error) {
	result, err := s.repo.Update(ctx, req)
	return result, rpcError(err)
}

func (s *DialogueServer) Delete(ctx context.Context, req *pb.Version) (*emptypb.Empty, error) {
	result, err := s.repo.Delete(ctx, req)
	return result, rpcError(err)
}

func (s *DialogueServer) CreateNode(ctx context.Context, req *pb.CreateNodeRequest) (*pb.Dialogue, error) {
	result, err := s.repo.CreateNode(ctx, req)
	return result, rpcError(err)
}

func (s *DialogueServer) GetNode(ctx context.Context, req *pb.Item) (*pb.Node, error) {
	result, err := s.repo.GetNode(ctx, req)
	return result, rpcError(err)
}

func (s *DialogueServer) UpdateNode(ctx context.Context, req *pb.UpdateNodeRequest) (*pb.Dialogue, error) {
	result, err := s.repo.UpdateNode(ctx, req)
	return result, rpcError(err)
}

func (s *DialogueServer) MoveNode(ctx context.Context, req *pb.MoveNodeRequest) (*pb.Dialogue, error) {
	result, err := s.repo.MoveNode(ctx, req)
	return result, rpcError(err)
}

func (s *DialogueServer) DeleteNode(ctx context.Context, req *pb.DeleteItemRequest) (*pb.Dialogue, error) {
	result, err := s.repo.DeleteNode(ctx, req)
	return result, rpcError(err)
}

func (s *DialogueServer) CreateEdge(ctx context.Context, req *pb.EdgeRequest) (*pb.Dialogue, error) {
	result, err := s.repo.CreateEdge(ctx, req)
	return result, rpcError(err)
}

func (s *DialogueServer) GetEdge(ctx context.Context, req *pb.Item) (*pb.Edge, error) {
	result, err := s.repo.GetEdge(ctx, req)
	return result, rpcError(err)
}

func (s *DialogueServer) UpdateEdge(ctx context.Context, req *pb.EdgeRequest) (*pb.Dialogue, error) {
	result, err := s.repo.UpdateEdge(ctx, req)
	return result, rpcError(err)
}

func (s *DialogueServer) DeleteEdge(ctx context.Context, req *pb.DeleteItemRequest) (*pb.Dialogue, error) {
	result, err := s.repo.DeleteEdge(ctx, req)
	return result, rpcError(err)
}
