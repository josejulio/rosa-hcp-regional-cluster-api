# Regional cluster frontend API

Frontend API for the regional cluster - provides APIs for managing the clusters.

The requests check authz to ensure the user can perform the operations.

## Sample request

To try the create request, one would do:

```shell
grpcurl -d '{"principal_id": "user123", "workspace_id": "my-workspace"}' -plaintext localhost:9000 regionalcluster.v1.RegionalCluster/CreateCluster
```
