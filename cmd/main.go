package main

import (
	"evaluator/internal/application"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

func init() {
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	logrus.SetOutput(logrus.StandardLogger().Out)
	logrus.SetLevel(logrus.DebugLevel)
}

func main() {

	rootCmd := &cobra.Command{
		Use:   "evaluator",
		Short: "Candidate CV evaluator with AI",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
		DisableSuggestions: true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}
	rootCmd.PersistentFlags().StringP("env", "e", ".env", "Env file to use")

	serveCmd := &cobra.Command{
		Use:   "serve",
		Short: "Run HTTP server",
		RunE: func(cmd *cobra.Command, args []string) error {
			envFile, err := cmd.Flags().GetString("env")
			if err != nil {
				return err
			}

			app, err := application.New(envFile)
			if err != nil {
				return err
			}
			return app.RunServer()
		},
	}

	rootCmd.AddCommand(serveCmd)
	rootCmd.Execute()
}
