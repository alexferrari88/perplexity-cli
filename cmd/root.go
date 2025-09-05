package cmd

import (
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var rootCmd = &cobra.Command{
	Use:   "perplexity-cli",
	Short: "CLI tool for Perplexity AI API",
	Long: `A cross-platform command-line interface for interacting with the Perplexity AI API.
    
Supports both synchronous and asynchronous chat completions with full API feature coverage.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)
	
	rootCmd.PersistentFlags().String("api-key", "", "Perplexity API key")
	rootCmd.PersistentFlags().String("config", "", "config file (default is $HOME/.perplexity-cli/config.yaml)")
	rootCmd.PersistentFlags().Bool("debug", false, "enable debug logging")
	rootCmd.PersistentFlags().String("output", "text", "output format (text|json)")
	
	viper.BindPFlag("api_key", rootCmd.PersistentFlags().Lookup("api-key"))
	viper.BindPFlag("debug", rootCmd.PersistentFlags().Lookup("debug"))
	viper.BindPFlag("output", rootCmd.PersistentFlags().Lookup("output"))
}

func initConfig() {
	if cfgFile := viper.GetString("config"); cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath("$HOME/.perplexity-cli")
		viper.AddConfigPath(".")
	}
	
	viper.SetEnvPrefix("PERPLEXITY")
	viper.AutomaticEnv()
	
	// Set defaults
	viper.SetDefault("model", "sonar")
	viper.SetDefault("timeout", 30)
	viper.SetDefault("temperature", 0.2)
	viper.SetDefault("max_tokens", 1000)
	
	viper.ReadInConfig()
}