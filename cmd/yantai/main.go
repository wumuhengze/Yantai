// Yantai CLI - scaffolding tool for the Yantai web framework.
//
// Usage:
//
//	yantai new my-project
//	yantai generate resource user --fields name:string,email:string,age:int
//	yantai generate migration add_user_table
package main

import (
	"os"

	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "yantai",
		Short: "Yantai web framework CLI",
		Long: `Yantai is a Go web framework built on Gin, GORM, and standard-library
principles. This CLI helps you scaffold projects and generate CRUD code.

Examples:
  yantai new my-project
  yantai generate resource user --fields name:string,email:string,age:int
  yantai generate migration add_user_table`,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	rootCmd.AddCommand(newCmd)
	rootCmd.AddCommand(generateCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Stderr.WriteString("Error: " + err.Error() + "\n")
		os.Exit(1)
	}
}
