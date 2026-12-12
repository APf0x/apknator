package cmd

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

//go:embed Manifest.json
var Manifest []byte

// per le variabili globali
var home string
var called_from string
var ver string

var rootCmd = &cobra.Command{
	Use:   "ap",
	Short: "ap is a fast, Gradle-free Android build tool",
	Long:  `A lightweight CLI tool to compile, dex, and sign Android APKs using raw build tools.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// use only to declare global variables you need everywhere
func init() {
	userDir, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}
	home = filepath.Join(userDir, ".cache", "android-sdk")

	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	called_from = dir
	ver = "35"
}
