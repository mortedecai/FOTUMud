package cli

import (
	"github.com/mortedecai/fotumud/server"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

/*
var rootCmd = &cobra.Command{
	Use:   "fotumud",
	Short: "Flight of the Unicorns MUD Server",
	Long:  `Flight of the Unicorns MUD Server`,
	Run: func(cmd *cobra.Command, args []string) {
		server, err := server.CreateServer()
		if err != nil {
			zap.S().Errorw("Server Exited", "error", server.Run())
			os.Exit(2)
		}
		err = server.Run()
		zap.S().Infow("Server Exited", "error", err)
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	zap.S().Infow("Execute Successful")
}
*/

var (
	rootCmd *cobra.Command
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
	cmd.AddCommand(&cobra.Command{
		Use:   "run",
		Short: "Run the FOTU server",
		Long: `Runs the FOTU server with the given configuration information:
				TBD`,
		RunE: func(cmd *cobra.Command, args []string) error {
			srvr, err := server.CreateServer()
			if err != nil {
				zap.S().Errorw("Failed to create server", "error", err)
				return err
			}
			zap.S().Infow("Created Server")
			return srvr.Run()
		},
	})
}
