package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/subosito/gotenv"
	"mattermost-chat-research.kepkin.github.com/pkg/curlparser"
	mm "mattermost-chat-research.kepkin.github.com/pkg/mm"
)

var rootCmd = &cobra.Command{
	Use:   "mm-toolbox",
	Short: "A toolbox for Mattermost",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if err := viper.BindPFlags(cmd.Flags()); err != nil {
			return err
		}

		curlFile = viper.GetString("curl-file")
		teamID = viper.GetString("team-id")
		mmEndpoint = viper.GetString("endpoint")
		debug = viper.GetBool("debug")

		if curlFile == "" {
			return fmt.Errorf("required flag \"curl-file\" not set")
		}
		return nil
	},
}

var (
	curlFile             string
	mmEndpoint           string
	teamID               string
	substituteConfigPath string
	debug                bool
	noSubstitute         bool
)

func initConfig() {
	gotenv.Load()

	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	viper.AutomaticEnv()

	// If a config file is found, read it in.
	_ = viper.ReadInConfig()
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&curlFile, "curl-file", "", "Path to the file containing the curl command")
	rootCmd.PersistentFlags().StringVar(&mmEndpoint, "endpoint", "", "Mattermost endpoint.")
	rootCmd.PersistentFlags().StringVar(&teamID, "team-id", "", "(optional) Team ID from mattermost. Usually it's only one team on server, so it will be deduced automatically.")
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "Will output all requests in curl format.")
	rootCmd.PersistentFlags().BoolVar(&noSubstitute, "no-substitute", false, "Will not substitute user IDs with roles.")
	rootCmd.PersistentFlags().StringVarP(&substituteConfigPath, "substitute-config", "s", "config.yaml", "Path to the assistant config file (YAML)")
}

func NewMMClientFromCurlFile(filePath string) (mm.Client, error) {
	client, endpoint, err := parseCurlFile(filePath)
	if err != nil {
		return nil, err
	}
	return mm.NewClient(client, endpoint), nil
}

func parseCurlFile(filePath string) (*http.Client, string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, "", err
	}
	result, endpoint, err := curlparser.NewClientFromCurl(string(data))
	if err != nil {
		return nil, "", err
	}

	if debug {
		http.DefaultTransport = &CurlLogRoundTripper{Base: http.DefaultTransport}
	}

	return result, endpoint, nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
