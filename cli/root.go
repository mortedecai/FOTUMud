package cli

import (
	"github.com/mortedecai/fotumud/server"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

var (
	rootCmd *cobra.Command
	//mudPort = 3160
	mudCfg = &server.Config{}
)

func init() {
	rootCmd = &cobra.Command{
		Use:   "fotumud",
		Short: "Flight of the Unicorns MUD",
		Long:  `Flight of the Unicorns MUD server`,
	}
	addRunCommand(rootCmd)
}

func Execute() {
	rootCmd.Execute()
}

func addRunCommand(cmd *cobra.Command) {
	runCmd := &cobra.Command{
		Use:   "run",
		Short: "Run the FOTU server",
		Long: `Runs the FOTU server with the given configuration information:
				TBD`,
		RunE: func(cmd *cobra.Command, args []string) error {
			srvr, err := server.CreateServer(*mudCfg)
			if err != nil {
				zap.S().Errorw("Failed to create server", "error", err)
				return err
			}
			zap.S().Infow("Created Server")
			return srvr.Run()
		},
	}
	runCmd.Flags().IntVarP(&mudCfg.Port, "port", "p", server.DefaultPort, "Port to listen on")
	cmd.AddCommand(runCmd)
}
