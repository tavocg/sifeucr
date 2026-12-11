/*
 * Copyright © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program. If not, see <http://www.gnu.org/licenses/>.
 */

// Package cmd handles command line interface
package cmd

import (
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/tavocg/sifeucr/meta"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   meta.AppName,
	Short: meta.AppDescription,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default \""+meta.AppName+".toml"+"\")")

	rootCmd.PersistentFlags().Bool("dev", false, "dev mode")
	cobra.CheckErr(viper.BindPFlag("dev", rootCmd.PersistentFlags().Lookup("dev")))

	rootCmd.PersistentFlags().String("db", filepath.Join("data", "db.sqlite"), "database connection string")
	cobra.CheckErr(viper.BindPFlag("db", rootCmd.PersistentFlags().Lookup("db")))
}
