/*
Copyright © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
*/

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// serveCmd represents the serve command
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "A brief description of your command",
	RunE:  serve,
}

func init() {
	rootCmd.AddCommand(serveCmd)
}

func serve(cmd *cobra.Command, args []string) error {
	fmt.Println("serve called")
	return nil
}
