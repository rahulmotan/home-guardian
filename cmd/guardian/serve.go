package main

import "github.com/spf13/cobra"

type serveCmd struct {
	serverConfigFilePath string
	debug                bool
	*cobra.Command
}

func newServeCommand() *serveCmd {
	cc := &cobra.Command{
		Use:   "serve",
		Short: "Run the DNS server",
	}
	s := &serveCmd{Command: cc}

	cc.Flags().BoolVarP(&s.debug, "debug", "d", false, "enable debug logging")
	cc.Flags().StringVarP(&s.serverConfigFilePath, "config", "c", "", "path to the configuration file")

	cc.RunE = s.run

	return s
}

func (s *serveCmd) run(cmd *cobra.Command, args []string) error {
	return nil
}
