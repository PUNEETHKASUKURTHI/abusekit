package main

import (
	"fmt"
	"log"
	"net/url"
	"os"

	"github.com/PUNEETHKASUKURTHI/abusekit/engine"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string
var workflowFile string

func main() {
	var rootCmd = &cobra.Command{
		Use:   "abusekit",
		Short: "AbuseKit - Authorized API Red-Team Framework",
	}

	var runCmd = &cobra.Command{
		Use:   "run [target_url]",
		Short: "Execute the stateful abuse simulation",
		Args:  cobra.ExactArgs(1),
		PreRun: func(cmd *cobra.Command, args []string) {
			enforceGuardrails(args[0])
		},
		Run: func(cmd *cobra.Command, args []string) {
			target := args[0]
			fmt.Printf("[+] Guardrails passed. Targeting: %s\n", target)

			// 1. Load the Attack Workflow
			wf, err := engine.LoadWorkflow(workflowFile)
			if err != nil {
				log.Fatalf("[-] Failed to load workflow: %v", err)
			}
			fmt.Printf("[*] Loaded Workflow: %s (%d steps)\n", wf.Name, len(wf.Steps))

			// 2. Loop through the steps and simulate loading the engines
			for i, step := range wf.Steps {
				fmt.Printf("\n[>] Executing Step %d: %s\n", i+1, step.Name)
				fmt.Printf("    %s %s%s\n", step.Method, target, step.Endpoint)

				// Here is where you would normally fire the HTTP client.
				// We'll simulate our engines waking up:
				fmt.Println("    [*] Analyzing response with DiffOracle...")
				fmt.Println("    [*] Queuing Race Condition Engine...")
			}

			fmt.Println("\n[+] Workflow execution complete.")
		},
	}

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "config.yaml", "config file")
	runCmd.Flags().StringVarP(&workflowFile, "workflow", "w", "workflow.yaml", "attack workflow template")
	rootCmd.AddCommand(runCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func enforceGuardrails(target string) {
	viper.SetConfigFile(cfgFile)
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("[-] Fatal: Could not read config file: %v", err)
	}

	allowedHosts := viper.GetStringSlice("allowed_hosts")
	parsedURL, err := url.Parse(target)
	if err != nil {
		log.Fatalf("[-] Fatal: Invalid target URL.")
	}

	hostAllowed := false
	for _, host := range allowedHosts {
		if parsedURL.Host == host {
			hostAllowed = true
			break
		}
	}
	if !hostAllowed {
		log.Fatalf("[-] GUARDRAIL BLOCKED: Host '%s' is not in the allowed_hosts list.", parsedURL.Host)
	}
}
