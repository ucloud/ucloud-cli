package udts

import (
	"fmt"

	"github.com/spf13/cobra"

	udtssdk "github.com/ucloud/ucloud-sdk-go/services/udts"
	sdk "github.com/ucloud/ucloud-sdk-go/ucloud"

	"github.com/ucloud/ucloud-cli/pkg/cli"
	"github.com/ucloud/ucloud-cli/pkg/command"
)

func newStop(ctx *cli.Context) *cobra.Command {
	client := cli.NewServiceClient(ctx, udtssdk.NewClient)
	req := client.NewStopUDTSTaskRequest()

	var ids []string
	var async bool

	cmd := &cobra.Command{
		Use:   "stop",
		Short: "Stop UDTS tasks",
		Long:  "Stop one or more running UDTS tasks.",
		Run: func(c *cobra.Command, args []string) {
			w := ctx.ProgressWriter()
			results := []cli.OpResultRow{}
			for _, idName := range ids {
				id := ctx.PickResourceID(idName)
				req.TaskId = sdk.String(id)
				if _, err := client.StopUDTSTask(req); err != nil {
					ctx.HandleError(err)
					continue
				}
				text := fmt.Sprintf("%s[%s] is stopping", commandName, id)
				if async {
					fmt.Fprintln(w, text)
				} else {
					ctx.PollerTo(w, describeByID(ctx)).Spoll(id, text, []string{
						stateStopped, stateStoppedUnrecoverable,
						stateFailed, stateFailedUnrecoverable,
					})
				}
				results = append(results, cli.OpResultRow{ResourceID: id, Action: "stop", Status: "Stopping"})
			}
			ctx.EmitResult(results...)
		},
	}

	flags := cmd.Flags()
	flags.SortFlags = false

	flags.StringSliceVar(&ids, resourceIDFlag, nil, "Required. Task ID(s) to stop.")
	req.Type = flags.String("type", "", "Optional. Task type: transfer or integration.")
	flags.BoolVar(&async, "async", false, "Optional. Do not wait for the operation to finish.")

	ctx.BindRegion(cmd, req)
	ctx.BindProjectID(cmd, req)

	cmd.MarkFlagRequired(resourceIDFlag)
	command.SetFlagValues(cmd, "type", "transfer", "integration")
	command.SetCompletion(cmd, resourceIDFlag, func() []string {
		return listTaskIDs(ctx, []string{stateStarted, stateChecking, stateDumping, stateLoading, stateSyncing, stateSynced, stateRetryPending}, derefStr(req.Region), derefStr(req.ProjectId))
	})

	return cmd
}
