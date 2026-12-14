package cmd

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Masterminds/semver"
	"github.com/monitor-io/monitorio-kubernetes/pkg"
	"github.com/monitor-io/monitorio-kubernetes/pkg/api"
	"github.com/monitor-io/monitorio-kubernetes/pkg/collector"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var dryRun bool

var agentCmd = &cobra.Command{
	PersistentPreRunE: initializeAgentConfig,
	Use:               "agent",
	Short:             "Run the monitorio-kubernetes agent against a Kubernetes cluster",
	RunE:              agentRun,
}

func checkVersion() {
	viperVersion := viper.GetString("version")
	if viperVersion == "" {
		return
	}

	currentVersion, err := semver.NewVersion(viperVersion)
	if err != nil {
		slog.Error("error parsing version from viper",
			"version", viperVersion,
			"error", err)
		return
	}
	latestVersion := pkg.GetLatestVersion()
	if latestVersion == "" {
		slog.Error("couldn't get version", "current_version", currentVersion)
		return
	}
	latestAvailableVersion, err := semver.NewVersion(latestVersion)
	if err != nil {
		slog.Error("error parsing latest available version",
			"version", latestVersion,
			"error", err)
		return
	}
	constraint, err := semver.NewConstraint("> " + currentVersion.String())
	if err != nil {
		slog.Error("error parsing version constraint", "error", err)
		return
	}
	if constraint.Check(latestAvailableVersion) {
		fmt.Printf(`
*************
A new version of monitorio-kubernetes is available!
You are using: %s
Latest version available with Helm: %s
*************
`, currentVersion.String(), latestAvailableVersion.String())
	}
}

func agentRun(cmd *cobra.Command, args []string) error {
	checkVersion()

	apiKey := viper.GetString("apikey")
	if apiKey == "" {
		return errors.New("a Monitor.io api key is required. Provide via --apikey, MONITORIO_API_KEY, or CRONITOR_API_KEY environment value")
	}
	cronitorApi := api.NewCronitorApi(apiKey, viper.GetBool("dryrun"))
	kubeconfig := viper.GetString("kubeconfig")
	if kubeconfig == "" {
		slog.Info("no kubeconfig provided, defaulting to in-cluster...")
	}
	namespace := viper.GetString("namespace")
	collection, err := collector.NewCronJobCollection(kubeconfig, namespace, &cronitorApi)
	if err != nil {
		return err
	}
	if err := collection.LoadAllExistingCronJobs(); err != nil {
		return err
	}
	collection.StartWatchingAll()

	gracefulExit := func() {
		collection.StopWatchingAll()
	}

	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
	select {
	case sig := <-c:
		slog.Info("received signal to exit", "signal", sig.String())
		gracefulExit()
	}
	// case <-leaderlost

	return nil
}

func init() {
	agentCmd.Flags().BoolVar(&dryRun, "dryrun", false, "Dry run, do not actually send updates to Monitor.io")

	//// Features
	agentCmd.Flags().Bool("ship-logs", false, "Collect and archive the logs from each CronJob run upon completion or failure")
	agentCmd.Flags().String("namespace", "", "Scope agent collection to only a single Kubernetes namespace")
	agentCmd.Flags().String("pod-filter", "", "Optional regular expression (on pod.name) to limit which pods are monitored")

	RootCmd.AddCommand(agentCmd)
}

func initializeAgentConfig(agentCmd *cobra.Command, args []string) error {
	resolveFlagOrEnv("dryrun", agentCmd.Flags().Lookup("dryrun"))
	resolveFlagOrEnv("ship-logs", agentCmd.Flags().Lookup("ship-logs"), "MONITORIO_AGENT_SHIP_LOGS", "CRONITOR_AGENT_SHIP_LOGS")
	resolveFlagOrEnv("pod-filter", agentCmd.Flags().Lookup("pod-filter"), "MONITORIO_AGENT_POD_FILTER", "CRONITOR_AGENT_POD_FILTER")
	resolveFlagOrEnv("namespace", agentCmd.Flags().Lookup("namespace"))

	// We need to add this because declaring PersistentPreRunE in this command
	// overrides the run coming from Root; it doesn't run both
	if agentCmd.Parent().PersistentPreRunE != nil {
		return agentCmd.Parent().PersistentPreRunE(agentCmd.Parent(), args)
	}

	return nil
}
