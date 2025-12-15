package biz

import "context"

type Authz interface {
	IsAllowedToCreateCluster(ctx context.Context, principalId string, workspaceId string) (bool, error)
}
