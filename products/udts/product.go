// Package udts implements the UDTS (UCloud Data Transmission Service) product
// for the ucloud-cli platform.
package udts

import (
	"github.com/spf13/cobra"

	"github.com/ucloud/ucloud-cli/pkg/cli"
	internaludts "github.com/ucloud/ucloud-cli/products/udts/internal/udts"
)

type product struct{}

func New() cli.Product { return product{} }

func (product) Metadata() cli.Metadata {
	return cli.Metadata{Name: "udts", Commands: []string{"udts"}}
}

func (product) NewCommand(ctx *cli.Context) []*cobra.Command {
	return []*cobra.Command{internaludts.NewCommand(ctx)}
}

var _ cli.Product = (*product)(nil)
