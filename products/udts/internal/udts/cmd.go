package udts

import (
	"github.com/spf13/cobra"

	"github.com/ucloud/ucloud-cli/pkg/cli"
)

// NewCommand builds the `udts` root command.
func NewCommand(ctx *cli.Context) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "udts",
		Short: "Manage UDTS data transmission tasks",
		Long:  "Manage UDTS (UCloud Data Transmission Service) tasks for data migration and integration.",
	}
	// Verbs added in subsequent tasks: list, create, delete, start, stop, status, history, precheck, precheck-result
	cmd.AddCommand(newList(ctx))
	cmd.AddCommand(newStatus(ctx))
	cmd.AddCommand(newDescribe(ctx))
	cmd.AddCommand(newStart(ctx))
	cmd.AddCommand(newStop(ctx))
	cmd.AddCommand(newCreate(ctx))
	cmd.AddCommand(newDelete(ctx))
	cmd.AddCommand(newHistory(ctx))
	cmd.AddCommand(newPrecheck(ctx))
	cmd.AddCommand(newPrecheckResult(ctx))
	return cmd
}
