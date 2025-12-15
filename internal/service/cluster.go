package service

import (
	"context"
	v1 "rosa-hcp-regional-cluster-api/api/regionalcluster/v1"
	"rosa-hcp-regional-cluster-api/internal/biz"
)

type ClusterService struct {
	v1.UnimplementedRegionalClusterServer
	uc *biz.ClusterUsecase
}

func NewClusterService(uc *biz.ClusterUsecase) *ClusterService {
	return &ClusterService{uc: uc}
}

func (s *ClusterService) CreateCluster(ctx context.Context, in *v1.CreateClusterRequest) (*v1.CreateClusterResponse, error) {
	c, err := s.uc.CreateCluster(ctx, in)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (s *ClusterService) Health(ctx context.Context, in *v1.HealthRequest) (*v1.HealthResponse, error) {
	return &v1.HealthResponse{
		Status: "OK",
	}, nil
}

func (s *ClusterService) Readiness(ctx context.Context, in *v1.ReadinessRequest) (*v1.ReadinessResponse, error) {
	return &v1.ReadinessResponse{
		Status: "OK",
	}, nil
}
