package service

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	pb "dragonforge/gen/api/scenario"
	"dragonforge/pkg/repository"
)

type ScenarioServer struct {
	pb.UnimplementedScenarioServiceServer
	repo repository.ScenarioRepository
}

func NewScenarioServer(repo repository.ScenarioRepository) *ScenarioServer {
	return &ScenarioServer{repo: repo}
}

func (s *ScenarioServer) Create(ctx context.Context, req *pb.Details) (*pb.Scenario, error) {
	result, err := s.repo.Create(ctx, req)
	return result, rpcError(err)
}

func (s *ScenarioServer) Get(ctx context.Context, req *pb.GetRequest) (*pb.Scenario, error) {
	result, err := s.repo.Get(ctx, req)
	return result, rpcError(err)
}

func (s *ScenarioServer) GetList(ctx context.Context, req *pb.GetListRequest) (*pb.GetListResponse, error) {
	result, err := s.repo.GetList(ctx, req)
	return result, rpcError(err)
}

func (s *ScenarioServer) Update(ctx context.Context, req *pb.UpdateRequest) (*pb.Scenario, error) {
	result, err := s.repo.Update(ctx, req)
	return result, rpcError(err)
}

func (s *ScenarioServer) Delete(ctx context.Context, req *pb.Version) (*emptypb.Empty, error) {
	result, err := s.repo.Delete(ctx, req)
	return result, rpcError(err)
}

func (s *ScenarioServer) CreateChapter(ctx context.Context, req *pb.ChapterRequest) (*pb.Scenario, error) {
	result, err := s.repo.CreateChapter(ctx, req)
	return result, rpcError(err)
}

func (s *ScenarioServer) GetChapter(ctx context.Context, req *pb.ChapterRef) (*pb.Chapter, error) {
	result, err := s.repo.GetChapter(ctx, req)
	return result, rpcError(err)
}

func (s *ScenarioServer) UpdateChapter(ctx context.Context, req *pb.ChapterRequest) (*pb.Scenario, error) {
	result, err := s.repo.UpdateChapter(ctx, req)
	return result, rpcError(err)
}

func (s *ScenarioServer) DeleteChapter(ctx context.Context, req *pb.ChapterRef) (*pb.Scenario, error) {
	result, err := s.repo.DeleteChapter(ctx, req)
	return result, rpcError(err)
}

func (s *ScenarioServer) ReorderChapters(ctx context.Context, req *pb.OrderRequest) (*pb.Scenario, error) {
	result, err := s.repo.ReorderChapters(ctx, req)
	return result, rpcError(err)
}

func (s *ScenarioServer) AttachCard(ctx context.Context, req *pb.CardRequest) (*pb.Scenario, error) {
	result, err := s.repo.AttachCard(ctx, req)
	return result, rpcError(err)
}

func (s *ScenarioServer) DetachCard(ctx context.Context, req *pb.CardRequest) (*pb.Scenario, error) {
	result, err := s.repo.DetachCard(ctx, req)
	return result, rpcError(err)
}

func (s *ScenarioServer) GetContent(ctx context.Context, req *pb.ChapterRef) (*pb.Content, error) {
	result, err := s.repo.GetContent(ctx, req)
	return result, rpcError(err)
}

func (s *ScenarioServer) SaveContent(ctx context.Context, req *pb.SaveContentRequest) (*pb.Scenario, error) {
	result, err := s.repo.SaveContent(ctx, req)
	return result, rpcError(err)
}
