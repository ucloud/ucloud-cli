package udts

import (
	"fmt"

	udtssdk "github.com/ucloud/ucloud-sdk-go/services/udts"
	sdk "github.com/ucloud/ucloud-sdk-go/ucloud"

	"github.com/ucloud/ucloud-cli/pkg/cli"
)

// listTaskIDs returns the resource-id completion candidates for --task-id,
// in the conventional "taskId/name" form. states, when non-nil, restricts
// candidates to those whose Status is in the set.
func listTaskIDs(ctx *cli.Context, states []string, region, projectID string) []string {
	client := cli.NewServiceClient(ctx, udtssdk.NewClient)
	req := client.NewListUDTSTaskRequest()
	req.Region = sdk.String(region)
	req.ProjectId = sdk.String(projectID)
	req.Limit = sdk.String("100")

	resp, err := client.ListUDTSTask(req)
	if err != nil {
		// Completion must never error out the shell.
		return nil
	}

	candidates := make([]string, 0, len(resp.Data))
	for _, t := range resp.Data {
		if !stateAllowed(t.Status, states) {
			continue
		}
		candidates = append(candidates, fmt.Sprintf("%s/%s", t.TaskId, t.Name))
	}
	return candidates
}

// stateAllowed reports whether state passes the optional allow-list.
// A nil allow-list means "any state".
func stateAllowed(state string, states []string) bool {
	if states == nil {
		return true
	}
	for _, s := range states {
		if s == state {
			return true
		}
	}
	return false
}

// derefStr safely dereferences a *string bound by a flag.
func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
