package udts

import (
	"fmt"

	"github.com/spf13/cobra"

	udtssdk "github.com/ucloud/ucloud-sdk-go/services/udts"
	sdk "github.com/ucloud/ucloud-sdk-go/ucloud"

	"github.com/ucloud/ucloud-cli/pkg/cli"
	"github.com/ucloud/ucloud-cli/pkg/command"
)

func newStart(ctx *cli.Context) *cobra.Command {
	client := cli.NewServiceClient(ctx, udtssdk.NewClient)
	req := client.NewStartUDTSTaskRequest()

	var ids []string
	var async bool

	cmd := &cobra.Command{
		Use:   "start",
		Short: "Start UDTS tasks",
		Long:  "Start one or more stopped UDTS tasks.",
		Run: func(c *cobra.Command, args []string) {
			w := ctx.ProgressWriter()
			results := []cli.OpResultRow{}
			for _, idName := range ids {
				id := ctx.PickResourceID(idName)
				req.TaskId = sdk.String(id)
				if _, err := client.StartUDTSTask(req); err != nil {
					ctx.HandleError(err)
					continue
				}
				text := fmt.Sprintf("%s[%s] is starting", commandName, id)
				if async {
					fmt.Fprintln(w, text)
				} else {
					ctx.PollerTo(w, describeByID(ctx)).Spoll(id, text, []string{
						stateStarted, stateChecking, stateDumping, stateLoading,
						stateSyncing, stateSynced, stateDone, stateSuccess,
						stateFailed, stateFailedUnrecoverable,
					})
				}
				results = append(results, cli.OpResultRow{ResourceID: id, Action: "start", Status: "Starting"})
			}
			ctx.EmitResult(results...)
		},
	}

	flags := cmd.Flags()
	flags.SortFlags = false

	flags.StringSliceVar(&ids, resourceIDFlag, nil, "Required. Task ID(s) to start.")
	req.Type = flags.String("type", "", "Optional. Task type: transfer or integration.")
	flags.BoolVar(&async, "async", false, "Optional. Do not wait for the operation to finish.")

	ctx.BindRegion(cmd, req)
	ctx.BindProjectID(cmd, req)

	cmd.MarkFlagRequired(resourceIDFlag)
	command.SetFlagValues(cmd, "type", "transfer", "integration")
	command.SetCompletion(cmd, resourceIDFlag, func() []string {
		return listTaskIDs(ctx, []string{stateCreated, stateStopped, stateFailed, stateFailedUnrecoverable}, derefStr(req.Region), derefStr(req.ProjectId))
	})

	return cmd
}
