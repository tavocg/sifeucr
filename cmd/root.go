/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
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
 * along with this program (see LICENSE). If not, see
 * <https://www.gnu.org/licenses/>.
 */

// Package cmd handles command line interface
package cmd

import (
	"log/slog"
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
	RunE:  serve,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig, initLogger)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default \""+meta.AppName+".toml"+"\")")

	rootCmd.PersistentFlags().Bool("dev", false, "dev mode")
	cobra.CheckErr(viper.BindPFlag("dev", rootCmd.PersistentFlags().Lookup("dev")))

	rootCmd.PersistentFlags().String("db", filepath.Join("data", "db.sqlite"), "database connection string")
	cobra.CheckErr(viper.BindPFlag("db", rootCmd.PersistentFlags().Lookup("db")))

	rootCmd.PersistentFlags().String("log-level", "info", "log level (debug, info, warn, error)")
	cobra.CheckErr(viper.BindPFlag("log_level", rootCmd.PersistentFlags().Lookup("log-level")))
}

// initLogger sets the default logger after config is loaded, so every slog
// call in the app uses the same handler: text in dev mode, JSON otherwise.
func initLogger() {
	levelName := viper.GetString("log_level")
	// Dev mode forces debug regardless of log_level.
	if viper.GetBool("dev") {
		levelName = "debug"
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(levelName)); err != nil {
		cobra.CheckErr(err)
	}
	opts := &slog.HandlerOptions{Level: level}
	var h slog.Handler
	if viper.GetBool("dev") {
		h = slog.NewTextHandler(os.Stderr, opts)
	} else {
		h = slog.NewJSONHandler(os.Stderr, opts)
	}
	slog.SetDefault(slog.New(h))
}
