package sample

import (
	"context"
	"fmt"
	"testing"

	yscli "github.com/jibutech/backup-saas-client"
)

func TestUpdateCluster(t *testing.T) {
	cfg := yscli.NewConfiguration()
	cli := yscli.NewAPIClient(cfg)
	cli.ChangeBasePath(apiEndpoint)

	tenant := "loutest1"
	res, _, err := cli.ClusterApi.GetCluster(context.TODO(), tenant, "lou1", nil)
	if err != nil {
		panic(err)
	}

	res.Spec.MaintenanceMode = true
	newRes, _, err := cli.ClusterApi.UpdateCluster(context.TODO(), tenant, "lou1", res)

	fmt.Println(newRes)

}
