package udts

import (
	"github.com/spf13/cobra"

	udtssdk "github.com/ucloud/ucloud-sdk-go/services/udts"
	sdk "github.com/ucloud/ucloud-sdk-go/ucloud"

	"github.com/ucloud/ucloud-cli/pkg/cli"
	"github.com/ucloud/ucloud-cli/pkg/command"
)

func newPrecheckResult(ctx *cli.Context) *cobra.Command {
	client := cli.NewServiceClient(ctx, udtssdk.NewClient)
	req := &getUDTSPrecheckTaskRequest{}

	var taskType string

	cmd := &cobra.Command{
		Use:   "precheck-result",
		Short: "Get the result of a UDTS precheck task",
		Long:  "Get the result of a UDTS precheck task by task ID.",
		Run: func(c *cobra.Command, args []string) {
			taskId, _ := c.Flags().GetString(resourceIDFlag)
			req.TaskId = sdk.String(ctx.PickResourceID(taskId))
			req.Type = sdk.String(taskType)
			resp, err := getUDTSPrecheckTask(client, req)
			if err != nil {
				ctx.HandleError(err)
				return
			}
			rows := make([]precheckResultRow, 0, len(resp.Data.PrecheckResultItem))
			for _, item := range resp.Data.PrecheckResultItem {
				rows = append(rows, precheckResultRow{
					Type:        item.Type,
					State:       item.State,
					ErrMessage:  item.ErrMessage,
					Instruction: item.Instruction,
					IsTarget:    item.IsTarget,
				})
			}
			ctx.PrintList(rows)
		},
	}

	flags := cmd.Flags()
	flags.SortFlags = false

	flags.String(resourceIDFlag, "", "Required. Task ID of the precheck task.")
	flags.StringVar(&taskType, "type", "", "Optional. Task type: transfer or integration.")

	ctx.BindRegion(cmd, req)
	ctx.BindProjectID(cmd, req)

	cmd.MarkFlagRequired(resourceIDFlag)
	command.SetCompletion(cmd, resourceIDFlag, func() []string {
		return listTaskIDs(ctx, nil, derefStr(req.Region), derefStr(req.ProjectId))
	})
	command.SetFlagValues(cmd, "type", taskTypeValues...)

	return cmd
}
