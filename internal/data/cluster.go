package data

import (
	"context"
	"github.com/google/uuid"

	"rosa-hcp-regional-cluster-api/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

type greeterRepo struct {
	log *log.Helper
}

func NewClusterRepo(logger log.Logger) biz.ClusterRepo {
	return &greeterRepo{
		log: log.NewHelper(logger),
	}
}

func (r *greeterRepo) Save(ctx context.Context, g *biz.Cluster) (*biz.Cluster, error) {
	// Call CLM
	clusterId, err := uuid.NewUUID()
	if err != nil {
		return nil, err
	}

	g.ClusterId = clusterId.String()
	return g, nil
}
