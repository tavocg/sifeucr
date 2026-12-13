/*
 * sifeucr - Sistema Integrado de la FEUCR
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See main.go for the full notice and LICENSE for the license terms.
 */

package cmd

import (
	"errors"
	"os"
	"runtime"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/tavocg/sifeucr/meta"
)

var envPrefix = strings.ToUpper(meta.AppName)

func initConfig() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		cobra.CheckErr(err)
	}

	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		for _, d := range configDirs() {
			viper.AddConfigPath(d)
		}

		viper.SetConfigType("toml")
		viper.SetConfigName(meta.AppName)
	}

	viper.SetEnvPrefix(envPrefix)
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	viper.AutomaticEnv()

	var notFound viper.ConfigFileNotFoundError
	if err := viper.ReadInConfig(); err != nil && !errors.As(err, &notFound) {
		cobra.CheckErr(err)
	}
}

// configDirs returns a slice of configuration directories according to OS
func configDirs() []string {
	dirs := []string{}

	if cwd, err := os.Getwd(); err != nil {
		dirs = append(dirs, cwd)
	}

	if home, err := os.UserConfigDir(); err != nil {
		dirs = append(dirs, home)
	}

	if system, err := systemConfigDir(); err != nil {
		dirs = append(dirs, system)
	}

	return dirs
}

// systemConfigDir returns the default root directory to use for system-specific
// configuration data. There should be an application-specific subdirectory
// within this one and use that.
func systemConfigDir() (string, error) {
	var dir string

	switch runtime.GOOS {
	case "windows":
		dir = os.Getenv("ProgramData")
		if dir == "" {
			return "", errors.New("%ProgramData% is not defined")
		}

	case "darwin":
		dir = "/Library/Application Support"

	default:
		dir = "/etc"
	}

	return dir, nil
}
