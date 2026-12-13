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
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/tavocg/go-kick/server"
	"github.com/tavocg/sifeucr/db"
	"github.com/tavocg/sifeucr/handler"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start server (default)",
	RunE:  serve,
}

func init() {
	rootCmd.AddCommand(serveCmd)

	f := rootCmd.PersistentFlags()
	f.String("host", "127.0.0.1", "address to listen on")
	f.Int("port", 8080, "port to listen on")
	f.Int("max-conns", 100, "maximum simultaneous connections (0 disables the limit)")
	f.Duration("read-timeout", 30*time.Second, "maximum duration for reading a whole request")
	f.Duration("read-header-timeout", 5*time.Second, "maximum duration for reading request headers")
	f.Duration("write-timeout", 30*time.Second, "maximum duration for writing a response")
	f.Duration("idle-timeout", 120*time.Second, "maximum time to wait for the next keep-alive request")
	f.Int("max-header-bytes", http.DefaultMaxHeaderBytes, "maximum size of request headers, in bytes")
	f.Int("max-header-values", http.DefaultMaxHeaderValueCount, "maximum number of request header values")

	// Config lives under [server], but flags and env vars keep their flat
	// names (--write-timeout, <PREFIX>_WRITE_TIMEOUT, ...).
	settings := []struct{ key, flag string }{
		{"server.host", "host"},
		{"server.port", "port"},
		{"server.max_conns", "max-conns"},
		{"server.read_timeout", "read-timeout"},
		{"server.read_header_timeout", "read-header-timeout"},
		{"server.write_timeout", "write-timeout"},
		{"server.idle_timeout", "idle-timeout"},
		{"server.max_header_bytes", "max-header-bytes"},
		{"server.max_header_values", "max-header-values"},
	}

	for _, s := range settings {
		cobra.CheckErr(viper.BindPFlag(s.key, f.Lookup(s.flag)))
		env := envPrefix + "_" + strings.ToUpper(strings.ReplaceAll(s.flag, "-", "_"))
		cobra.CheckErr(viper.BindEnv(s.key, env))
	}
}

func serve(cmd *cobra.Command, args []string) error {
	port := viper.GetInt("server.port")
	if port < 1 || port > 65535 {
		return fmt.Errorf("invalid port: %d", port)
	}
	// A port coming from a flag, an env var (including .env) or the config file
	// is a request: never silently move to another one if it cannot be bound.
	_, fromEnv := os.LookupEnv(envPrefix + "_PORT")
	explicitPort := cmd.Flags().Changed("port") || fromEnv || viper.InConfig("server.port")
	if viper.GetInt("server.max_conns") < 0 {
		return fmt.Errorf("max-conns cannot be negative")
	}

	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := db.Init(ctx, viper.GetString("db")); err != nil {
		return err
	}
	defer db.Close()

	cfg := server.Config{
		Host:                viper.GetString("server.host"),
		Port:                port,
		PortExplicit:        explicitPort,
		Handler:             handler.Handler(ctx, viper.GetBool("dev")),
		MaxConns:            viper.GetInt("server.max_conns"),
		ReadTimeout:         viper.GetDuration("server.read_timeout"),
		ReadHeaderTimeout:   viper.GetDuration("server.read_header_timeout"),
		WriteTimeout:        viper.GetDuration("server.write_timeout"),
		IdleTimeout:         viper.GetDuration("server.idle_timeout"),
		MaxHeaderBytes:      viper.GetInt("server.max_header_bytes"),
		MaxHeaderValueCount: viper.GetInt("server.max_header_values"),
	}

	slog.DebugContext(ctx, "server config",
		"host", cfg.Host,
		"port", cfg.Port,
		"max_conns", cfg.MaxConns,
		"read_timeout", cfg.ReadTimeout.String(),
		"read_header_timeout", cfg.ReadHeaderTimeout.String(),
		"write_timeout", cfg.WriteTimeout.String(),
		"idle_timeout", cfg.IdleTimeout.String(),
		"max_header_bytes", cfg.MaxHeaderBytes,
		"max_header_values", cfg.MaxHeaderValueCount,
	)

	err := server.Run(ctx, cfg)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "server stopped")
	return nil
}
