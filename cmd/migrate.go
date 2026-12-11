/*
Copyright © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
*/

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// migrateCmd represents the migrate command
var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Run database migrations",
	RunE:  migrate,
}

func init() {
	rootCmd.AddCommand(migrateCmd)
}

func migrate(cmd *cobra.Command, args []string) error {
	fmt.Println("migrate called")
	return nil
}
