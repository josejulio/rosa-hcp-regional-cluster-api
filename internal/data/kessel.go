package data

import (
	"context"
	"os"
	"rosa-hcp-regional-cluster-api/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/project-kessel/kessel-sdk-go/kessel/inventory/v1beta2"
	v2 "github.com/project-kessel/kessel-sdk-go/kessel/rbac/v2"
	"google.golang.org/grpc"
)

const relationCreateCluster = "regional_cluster_cluster_create"

type kesselRepo struct {
	log    *log.Helper
	client v1beta2.KesselInventoryServiceClient
	conn   *grpc.ClientConn
}

func NewKesselRepo(logger log.Logger) (biz.Authz, error) {
	kesselEndpoint := os.Getenv("KESSEL_ENDPOINT") // Move to config
	if kesselEndpoint == "" {
		kesselEndpoint = "localhost:9100"
	}

	client, connection, err := v1beta2.NewClientBuilder(kesselEndpoint).Insecure().Build()
	if err != nil {
		return nil, err
	}

	return &kesselRepo{
		log:    log.NewHelper(logger),
		client: client,
		conn:   connection,
	}, nil
}

func (r *kesselRepo) IsAllowedToCreateCluster(ctx context.Context, principalId string, workspaceId string) (bool, error) {
	v2.WorkspaceType()
	response, err := r.client.Check(ctx, &v1beta2.CheckRequest{
		Object:   v2.WorkspaceResource(workspaceId),
		Relation: relationCreateCluster,
		Subject:  v2.PrincipalSubject(principalId, "redhat"),
	})

	if err != nil {
		return false, err
	}

	return response.Allowed == v1beta2.Allowed_ALLOWED_TRUE, nil
}
