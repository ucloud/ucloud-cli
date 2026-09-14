package udts

import (
	"fmt"

	"github.com/spf13/cobra"

	udtssdk "github.com/ucloud/ucloud-sdk-go/services/udts"

	"github.com/ucloud/ucloud-cli/pkg/cli"
	"github.com/ucloud/ucloud-cli/pkg/command"
)

func newStatus(ctx *cli.Context) *cobra.Command {
	client := cli.NewServiceClient(ctx, udtssdk.NewClient)
	req := client.NewGetUDTSTaskStatusRequest()

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show runtime status of a UDTS task",
		Long:  "Show the runtime status, progress, and sync position of a UDTS task.",
		Run: func(c *cobra.Command, args []string) {
			*req.TaskId = ctx.PickResourceID(*req.TaskId)
			resp, err := client.GetUDTSTaskStatus(req)
			if err != nil {
				ctx.HandleError(err)
				return
			}
			d := resp.Data
			rows := []cli.DescribeRow{
				{Attribute: "TaskId", Content: *req.TaskId},
				{Attribute: "Status", Content: d.Status},
				{Attribute: "FailedMessage", Content: orDash(d.FailedMessage)},
				{Attribute: "CurRetryCount", Content: fmt.Sprintf("%d", d.CurRetryCount)},
				{Attribute: "MaxRetryCount", Content: fmt.Sprintf("%d", d.MaxRetryCount)},
				{Attribute: "Progress(%)", Content: formatProgress(d.Progress.Percentage)},
				{Attribute: "Migrated", Content: fmt.Sprintf("%d / %d", d.Progress.CurCount, d.Progress.TotalCount)},
				{Attribute: "Elapsed(s)", Content: fmt.Sprintf("%d / %d", d.Progress.CurDuration, d.Progress.TotalDuration)},
				{Attribute: "BinlogName", Content: d.Sync.BinlogName},
				{Attribute: "BinlogPos", Content: fmt.Sprintf("%d", d.Sync.BinlogPos)},
				{Attribute: "BinlogGTID", Content: d.Sync.BinlogGTID},
			}
			ctx.PrintList(rows)
		},
	}

	flags := cmd.Flags()
	flags.SortFlags = false

	req.TaskId = flags.String(resourceIDFlag, "", "Required. Task ID of the UDTS task.")
	req.Type = flags.String("type", "", "Optional. Task type: transfer or integration.")

	ctx.BindRegion(cmd, req)
	ctx.BindProjectID(cmd, req)

	cmd.MarkFlagRequired(resourceIDFlag)
	command.SetFlagValues(cmd, "type", "transfer", "integration")
	command.SetCompletion(cmd, resourceIDFlag, func() []string {
		return listTaskIDs(ctx, nil, derefStr(req.Region), derefStr(req.ProjectId))
	})

	return cmd
}

// orDash returns s if non-empty, otherwise "-".
func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
