package udts

import (
	udtssdk "github.com/ucloud/ucloud-sdk-go/services/udts"
	sdk "github.com/ucloud/ucloud-sdk-go/ucloud"
	"github.com/ucloud/ucloud-sdk-go/ucloud/request"

	"github.com/ucloud/ucloud-cli/pkg/cli"
)

// describeByID returns the Poller describe func: given a task id it fetches
// the current task status via GetUDTSTaskStatus so the Poller can read its
// Status field. The poller reads stateFields ["State","Status"]; StatusData
// has a Status field, so it is picked up.
func describeByID(ctx *cli.Context) func(string, *request.CommonBase) (interface{}, error) {
	return func(id string, common *request.CommonBase) (interface{}, error) {
		client := cli.NewServiceClient(ctx, udtssdk.NewClient)
		req := client.NewGetUDTSTaskStatusRequest()
		if common != nil {
			req.CommonBase = *common
		}
		req.TaskId = sdk.String(id)
		resp, err := client.GetUDTSTaskStatus(req)
		if err != nil {
			return nil, err
		}
		return &resp.Data, nil
	}
}
