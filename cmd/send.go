package cmd

import (
	"errors"

	"github.com/spf13/cobra"
)

func newSendCommand(options *transferOptions) *cobra.Command {
	var address, input string
	cmd := &cobra.Command{
		Use:     "send",
		Short:   "Send a file over TCP",
		Example: "  rcp send -d 192.0.2.1:1987 -i inputfile",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			transfer := options.transfer
			transfer.DialAddr, transfer.Input = address, input
			if input == "" && options.dummySize == "" {
				return errors.New("--input or --dummyInput is required")
			}
			if address == "" && !transfer.DummyOutput {
				return errors.New("--dialAddr is required unless --dummyOutput is set")
			}
			return options.run(cmd, transfer)
		},
	}
	cmd.Flags().StringVarP(&address, "dialAddr", "d", "", "destination TCP address")
	cmd.Flags().StringVarP(&input, "input", "i", "", "input filename")
	return cmd
}
