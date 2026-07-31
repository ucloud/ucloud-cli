package udts

import (
	"github.com/spf13/cobra"

	udtssdk "github.com/ucloud/ucloud-sdk-go/services/udts"

	"github.com/ucloud/ucloud-cli/pkg/cli"
	"github.com/ucloud/ucloud-cli/pkg/command"
)

func newList(ctx *cli.Context) *cobra.Command {
	client := cli.NewServiceClient(ctx, udtssdk.NewClient)
	req := client.NewListUDTSTaskRequest()

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List UDTS tasks",
		Long:  "List UDTS data transmission tasks in the active region and project.",
		Run: func(c *cobra.Command, args []string) {
			resp, err := client.ListUDTSTask(req)
			if err != nil {
				ctx.HandleError(err)
				return
			}
			rows := make([]taskRow, 0, len(resp.Data))
			for _, t := range resp.Data {
				rows = append(rows, taskRow{
					TaskId:        t.TaskId,
					Name:          t.Name,
					Type:          t.Type,
					ServiceType:   t.ServiceType,
					Status:        t.Status,
					Progress:      formatProgress(t.Progress.Percentage),
					CurRetryCount: t.CurRetryCount,
					MaxRetryCount: t.MaxRetryCount,
					ChargeType:    t.ChargeType,
					CreateTime:    formatTimestamp(t.CreateTime),
					ExpireTime:    formatTimestamp(t.ExpireTime),
					AutoRenew:     t.AutoRenew,
					IsExpire:      t.IsExpire,
				})
			}
			ctx.PrintList(rows)
		},
	}

	flags := cmd.Flags()
	flags.SortFlags = false

	// Limit/Offset are *string in the UDTS SDK (not *int), so BindCommonParams
	// would panic on reflection. Bind region/zone/project individually and
	// wire limit/offset manually with string flags.
	var limit, offset string
	flags.StringVar(&limit, "limit", "20", "Optional. Maximum number of tasks per page.")
	flags.StringVar(&offset, "offset", "0", "Optional. Page offset.")
	req.Limit = &limit
	req.Offset = &offset

	req.Type = flags.String("type", "", "Optional. Task type: transfer or integration.")
	command.SetFlagValues(cmd, "type", "transfer", "integration")

	ctx.BindRegion(cmd, req)
	ctx.BindZone(cmd, req)
	ctx.BindProjectID(cmd, req)

	return cmd
}
