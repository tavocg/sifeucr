/*
 * Copyright © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 */

package cmd

import (
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/tavocg/sifeucr/db"
	"github.com/tavocg/sifeucr/server"
)

// serveCmd represents the serve command
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start server (default)",
	RunE:  serve,
}

func init() {
	rootCmd.AddCommand(serveCmd)

	// Persistent so they work both with and without the `serve` subcommand.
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

	for _, name := range []string{
		"host", "port", "max-conns",
		"read-timeout", "read-header-timeout", "write-timeout", "idle-timeout",
		"max-header-bytes", "max-header-values",
	} {
		cobra.CheckErr(viper.BindPFlag(name, f.Lookup(name)))
	}
}

func serve(cmd *cobra.Command, args []string) error {
	port := viper.GetInt("port")
	if port < 1 || port > 65535 {
		return fmt.Errorf("invalid port: %d", port)
	}
	if viper.GetInt("max-conns") < 0 {
		return fmt.Errorf("max-conns cannot be negative")
	}

	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := db.Init(ctx, viper.GetString("db")); err != nil {
		return err
	}
	defer db.Close()

	return server.Run(ctx, server.Config{
		Host:                viper.GetString("host"),
		Port:                port,
		MaxConns:            viper.GetInt("max-conns"),
		ReadTimeout:         viper.GetDuration("read-timeout"),
		ReadHeaderTimeout:   viper.GetDuration("read-header-timeout"),
		WriteTimeout:        viper.GetDuration("write-timeout"),
		IdleTimeout:         viper.GetDuration("idle-timeout"),
		MaxHeaderBytes:      viper.GetInt("max-header-bytes"),
		MaxHeaderValueCount: viper.GetInt("max-header-values"),
	})
}
