package ploscli

import (
	"github.com/loveyourstack/lys-ref/cmd/refcli/cliapp"
	"github.com/spf13/cobra"
)

func NewCmd(cliApp *cliapp.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "plos",
		Short: "PLOS commands",
	}

	cmd.AddCommand(AddDocumentsCmd(cliApp))

	return cmd
}
