package udts

import (
	"fmt"

	"github.com/spf13/cobra"

	sdkudts "github.com/ucloud/ucloud-sdk-go/services/udts"
	sdk "github.com/ucloud/ucloud-sdk-go/ucloud"

	"github.com/ucloud/ucloud-cli/pkg/cli"
	"github.com/ucloud/ucloud-cli/pkg/command"
)

func newDelete(ctx *cli.Context) *cobra.Command {
	client := cli.NewServiceClient(ctx, sdkudts.NewClient)
	req := &deleteUDTSTaskRequest{}

	var ids []string
	var yes bool
	var taskType string

	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete UDTS tasks",
		Long:  "Delete one or more UDTS tasks by task ID. This is a destructive operation.",
		Run: func(c *cobra.Command, args []string) {
			ok, err := ctx.Confirm(yes, "Are you sure you want to delete the task(s)?")
			if err != nil {
				ctx.HandleError(err)
				return
			}
			if !ok {
				return
			}
			w := ctx.ProgressWriter()
			results := []cli.OpResultRow{}
			for _, idName := range ids {
				id := ctx.PickResourceID(idName)
				req.TaskId = sdk.String(id)
				req.Type = sdk.String(taskType)
				if _, err := deleteUDTSTask(client, req); err != nil {
					ctx.HandleError(err)
					continue
				}
				fmt.Fprintf(w, "%s[%s] deleted\n", commandName, id)
				results = append(results, cli.OpResultRow{ResourceID: id, Action: "delete", Status: "Deleted"})
			}
			ctx.EmitResult(results...)
		},
	}

	flags := cmd.Flags()
	flags.SortFlags = false

	flags.StringSliceVar(&ids, resourceIDFlag, nil, "Required. Task ID(s) to delete.")
	flags.BoolVarP(&yes, "yes", "y", false, "Optional. Skip the confirmation prompt.")
	flags.StringVar(&taskType, "type", "transfer", "Optional. Task type: transfer or integration.")

	ctx.BindRegion(cmd, req)
	ctx.BindProjectID(cmd, req)

	cmd.MarkFlagRequired(resourceIDFlag)
	command.SetCompletion(cmd, resourceIDFlag, func() []string {
		return listTaskIDs(ctx, nil, derefStr(req.Region), derefStr(req.ProjectId))
	})
	command.SetFlagValues(cmd, "type", taskTypeValues...)

	return cmd
}
