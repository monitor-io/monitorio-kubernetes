package cmd

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"regexp"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

var RootCmd = &cobra.Command{
	PersistentPreRunE: initializeConfig,
	Use:               "monitorio-kubernetes",
}

func Execute() {
	if err := RootCmd.Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	RootCmd.PersistentFlags().String("kubeconfig", "", "path to a kubeconfig to use")
	RootCmd.PersistentFlags().String("apikey", "", "Monitor.io API key")
	RootCmd.PersistentFlags().String("hostname-override", "", "App hostname to use (mainly for testing)")
	RootCmd.PersistentFlags().String("log-level", "", "Minimum log level to print for the agent (DEBUG, INFO, WARN, ERROR)")
	RootCmd.PersistentFlags().String("log-format", "", "Log output format (text, json)")
	_ = RootCmd.PersistentFlags().MarkHidden("hostname-override")
	RootCmd.PersistentFlags().Bool("dev", false, "Set the CLI to dev mode (for things like logs, etc.)")
	_ = RootCmd.PersistentFlags().MarkHidden("dev")
}

func resolveFlagOrEnv(key string, flag *pflag.Flag, envNames ...string) {
	if flag != nil {
		_ = viper.BindPFlag(key, flag)
		if flag.Changed {
			viper.Set(key, flag.Value.String())
			return
		}
	}
	for _, envName := range envNames {
		if val := os.Getenv(envName); val != "" {
			viper.Set(key, val)
			return
		}
	}
	if flag != nil {
		viper.Set(key, flag.DefValue)
	} else {
		viper.Set(key, "")
	}
}

func initializeConfig(cmd *cobra.Command, args []string) error {
	resolveFlagOrEnv("kubeconfig", cmd.Flags().Lookup("kubeconfig"))
	resolveFlagOrEnv("hostname-override", cmd.Flags().Lookup("hostname-override"), "MONITORIO_HOSTNAME_OVERRIDE", "CRONITOR_HOSTNAME_OVERRIDE")
	resolveFlagOrEnv("dev", cmd.Flags().Lookup("dev"))
	resolveFlagOrEnv("log-level", cmd.Flags().Lookup("log-level"))
	resolveFlagOrEnv("log-format", cmd.Flags().Lookup("log-format"))
	resolveFlagOrEnv("version", nil, "APP_VERSION")

	resolveFlagOrEnv("apikey", cmd.Flags().Lookup("apikey"), "MONITORIO_API_KEY", "CRONITOR_API_KEY")
	apiKey := viper.GetString("apikey")

	if apiKey == "<api key>" {
		message := "A valid api key is required. You used the string '<api key>' as the api key, which is invalid"
		slog.Error(message)
		return errors.New(message)
	} else if matched, _ := regexp.MatchString(`[\w0-9]+`, apiKey); !matched {
		message := "you have provided an invalid API key. Monitor.io API keys are comprised only of number and letter characters"
		slog.Error(message)
		return errors.New(message)
	}

	// Configure logging based on level and format
	logLevel := viper.GetString("log-level")
	logFormat := viper.GetString("log-format")

	if logLevel != "" || logFormat != "" {
		var level slog.Level
		switch logLevel {
		case "DEBUG":
			level = slog.LevelDebug
		case "INFO", "":
			level = slog.LevelInfo
		case "WARN":
			level = slog.LevelWarn
		case "ERROR":
			level = slog.LevelError
		default:
			return fmt.Errorf("invalid log level: %s", logLevel)
		}

		opts := &slog.HandlerOptions{
			Level: level,
		}

		var handler slog.Handler
		switch logFormat {
		case "json":
			handler = slog.NewJSONHandler(os.Stdout, opts)
		case "text", "":
			handler = slog.NewTextHandler(os.Stdout, opts)
		default:
			return fmt.Errorf("invalid log format: %s (must be 'text' or 'json')", logFormat)
		}

		slog.SetDefault(slog.New(handler))
	}

	return nil
}
