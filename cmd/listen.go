package cmd

import (
	"errors"

	"github.com/spf13/cobra"
)

func newListenCommand(options *transferOptions) *cobra.Command {
	var address, output string
	cmd := &cobra.Command{
		Use:     "listen",
		Short:   "Receive a file over TCP",
		Example: "  rcp listen -l :1987 -o outputfile",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			transfer := options.transfer
			transfer.ListenAddr, transfer.Output = address, output
			if output == "" && !transfer.DummyOutput {
				return errors.New("--output or --dummyOutput is required")
			}
			return options.run(cmd, transfer)
		},
	}
	cmd.Flags().StringVarP(&address, "listenAddr", "l", "0.0.0.0:1987", "listen address")
	cmd.Flags().StringVarP(&output, "output", "o", "", "output filename")
	return cmd
}
