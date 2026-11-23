package ploscli

import (
	"fmt"
	"strconv"

	"github.com/loveyourstack/lys-ref/cmd/refcli/cliapp"
	"github.com/spf13/cobra"
)

func AddDocumentsCmd(cliApp *cliapp.App) *cobra.Command {
	return &cobra.Command{
		Use:  "addDocuments [titleSearch] [n]", // pass titleSearch and n
		Long: "Adds PLOS documents to the database. It fetches documents from the PLOS API based on the title search and number of documents specified.",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			ctx := cmd.Context()

			titleSearch := args[0]
			n, err := strconv.Atoi(args[1])
			if err != nil {
				return fmt.Errorf("invalid value for n: %w", err)
			}

			err = cliApp.PlosSvc.AddDocuments(ctx, cliApp.Db, titleSearch, n)
			if err != nil {
				return fmt.Errorf("cliApp.PlosSvc.AddDocuments failed: %w", err)
			}

			return nil
		},
	}
}
