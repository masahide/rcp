package cmd

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/signal"

	"github.com/masahide/rcp/pkg/bytesize"
	"github.com/masahide/rcp/pkg/rcp"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

type transferOptions struct {
	transfer  rcp.Rcp
	dummySize string
}

// Execute runs the CLI and uses a nonzero exit code if a command fails.
func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := newRootCommand().ExecuteContext(ctx)
	stop()
	if err != nil {
		os.Exit(1)
	}
}

func newRootCommand() *cobra.Command {
	var config string
	options := transferOptions{}
	root := &cobra.Command{
		Use:          "rcp",
		Short:        "Transfer files over TCP",
		SilenceUsage: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return applyConfig(cmd, config)
		},
	}
	flags := root.PersistentFlags()
	flags.StringVar(&config, "config", "", "config file (default: $HOME/.rcp.yaml)")
	flags.IntVar(&options.transfer.MaxBufNum, "maxBufNum", 100, "maximum number of transfer buffers")
	flags.IntVar(&options.transfer.BufSize, "bufSize", 10*1024*1024, "transfer buffer size in bytes")
	flags.BoolVarP(&options.transfer.SingleThread, "singlThread", "s", false, "copy without parallel buffering")
	flags.StringVar(&options.dummySize, "dummyInput", "", "generate zero bytes (e.g. 100MB, 4K, 10g)")
	flags.BoolVar(&options.transfer.DummyOutput, "dummyOutput", false, "discard output")
	root.AddCommand(newListenCommand(&options), newSendCommand(&options))
	return root
}

func applyConfig(cmd *cobra.Command, path string) error {
	config := viper.New()
	if path != "" {
		config.SetConfigFile(path)
	} else if home, err := os.UserHomeDir(); err == nil {
		config.AddConfigPath(home)
		config.SetConfigName(".rcp")
	}
	if err := config.ReadInConfig(); err != nil {
		var missing viper.ConfigFileNotFoundError
		if path != "" || !errors.As(err, &missing) {
			return fmt.Errorf("read config: %w", err)
		}
	}
	config.SetEnvPrefix("rcp")
	config.AutomaticEnv()

	var flagErr error
	cmd.Flags().VisitAll(func(flag *pflag.Flag) {
		if flagErr != nil || flag.Changed || flag.Name == "config" || flag.Name == "help" || !config.IsSet(flag.Name) {
			return
		}
		if err := cmd.Flags().Set(flag.Name, fmt.Sprint(config.Get(flag.Name))); err != nil {
			flagErr = fmt.Errorf("invalid config value for --%s: %w", flag.Name, err)
		}
	})
	return flagErr
}

func (options *transferOptions) run(cmd *cobra.Command, transfer rcp.Rcp) error {
	if options.dummySize != "" {
		size, err := bytesize.Parse(options.dummySize)
		if err != nil || size == 0 || size > math.MaxInt64 {
			return fmt.Errorf("invalid --dummyInput size %q", options.dummySize)
		}
		transfer.DummyInput = int64(size)
	}
	if _, err := transfer.ReadWriteContext(cmd.Context()); err != nil {
		return err
	}
	dashboard := transfer.SpeedDashboard
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "%s\n%s\n%s\n%s\n",
		dashboard.Input.Title, dashboard.Output.Title, dashboard.Buffer.Title, dashboard.Progress.Title)
	return err
}
