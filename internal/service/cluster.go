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
