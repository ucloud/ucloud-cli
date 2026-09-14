package udts

import (
	"github.com/spf13/cobra"

	udtssdk "github.com/ucloud/ucloud-sdk-go/services/udts"

	"github.com/ucloud/ucloud-cli/pkg/cli"
	"github.com/ucloud/ucloud-cli/pkg/command"
)

func newHistory(ctx *cli.Context) *cobra.Command {
	client := cli.NewServiceClient(ctx, udtssdk.NewClient)
	req := client.NewGetUDTSTaskHistoryRequest()

	cmd := &cobra.Command{
		Use:   "history",
		Short: "Show state transition history of a UDTS task",
		Long:  "Show the state transition history of a UDTS task by task ID.",
		Run: func(c *cobra.Command, args []string) {
			*req.TaskId = ctx.PickResourceID(*req.TaskId)
			resp, err := client.GetUDTSTaskHistory(req)
			if err != nil {
				ctx.HandleError(err)
				return
			}
			rows := make([]historyRow, 0, len(resp.Data))
			for _, h := range resp.Data {
				rows = append(rows, historyRow{
					CreateTimeH: h.CreateTimeH,
					AntState:    h.AntState,
					AntID:       h.AntID,
					CreateTime:  h.CreateTime,
				})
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
	command.SetCompletion(cmd, resourceIDFlag, func() []string {
		return listTaskIDs(ctx, nil, derefStr(req.Region), derefStr(req.ProjectId))
	})
	command.SetFlagValues(cmd, "type", taskTypeValues...)

	return cmd
}
