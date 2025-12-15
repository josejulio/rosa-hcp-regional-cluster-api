package biz

import (
	"context"

	v1 "rosa-hcp-regional-cluster-api/api/regionalcluster/v1"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
)

type Cluster struct {
	ClusterId string
}

type ClusterRepo interface {
	Save(context.Context, *Cluster) (*Cluster, error)
}

type ClusterUsecase struct {
	repo       ClusterRepo
	kesselRepo Authz
	log        *log.Helper
}

func NewClusterUsecase(repo ClusterRepo, kesselRepo Authz, logger log.Logger) *ClusterUsecase {
	return &ClusterUsecase{repo: repo, kesselRepo: kesselRepo, log: log.NewHelper(logger)}
}

func (uc *ClusterUsecase) CreateCluster(ctx context.Context, request *v1.CreateClusterRequest) (*v1.CreateClusterResponse, error) {
	uc.log.WithContext(ctx).Infof("CreateCluster")
	allowed, err := uc.kesselRepo.IsAllowedToCreateCluster(ctx, request.PrincipalId, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	if !allowed {
		return nil, errors.Forbidden("Forbidden cluster creation", "Principal is not allowed to create a cluster in this region")
	}

	cluster, err := uc.repo.Save(ctx, &Cluster{})
	if err != nil {
		return nil, err
	}

	return &v1.CreateClusterResponse{ClusterId: cluster.ClusterId}, nil
}
