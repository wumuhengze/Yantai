package main

import (
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/spf13/cobra"
)

// newCmd represents the `yantai new <name>` command.
var newCmd = &cobra.Command{
	Use:   "new <project-name>",
	Short: "Create a new Yantai project",
	Long: `Scaffolds a new Yantai web application project with a standard
directory layout including config, handlers, services, models, and migrations.`,
	Args: cobra.ExactArgs(1),
	RunE: runNew,
}

func runNew(cmd *cobra.Command, args []string) error {
	projectName := args[0]

	// Expand relative paths.  If projectName is just a name (no path separators)
	// create it under the current working directory.
	if !filepath.IsAbs(projectName) && !containsPathSeparator(projectName) {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("get working directory: %w", err)
		}
		projectName = filepath.Join(cwd, projectName)
	}

	absPath, err := filepath.Abs(projectName)
	if err != nil {
		return fmt.Errorf("resolve path: %w", err)
	}

	// Prevent accidentally overwriting an existing non-empty directory.
	if info, statErr := os.Stat(absPath); statErr == nil {
		if !info.IsDir() {
			return fmt.Errorf("%q already exists and is not a directory", absPath)
		}
		entries, readErr := os.ReadDir(absPath)
		if readErr == nil && len(entries) > 0 {
			return fmt.Errorf("directory %q already exists and is not empty", absPath)
		}
	}

	moduleName := filepath.Base(absPath)

	// Directory layout
	dirs := []string{
		absPath,
		filepath.Join(absPath, "config"),
		filepath.Join(absPath, "internal", "handler"),
		filepath.Join(absPath, "internal", "service"),
		filepath.Join(absPath, "internal", "model"),
		filepath.Join(absPath, "internal", "router"),
		filepath.Join(absPath, "migrations"),
	}

	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			return fmt.Errorf("create directory %s: %w", d, err)
		}
	}

	// Write main.go
	if err := writeTemplateFile(
		filepath.Join(absPath, "main.go"),
		"main.go",
		mainGoTemplate,
		map[string]string{"Module": moduleName},
	); err != nil {
		return err
	}

	// Write go.mod
	if err := writeTemplateFile(
		filepath.Join(absPath, "go.mod"),
		"go.mod",
		goModTemplate,
		map[string]string{"Module": moduleName},
	); err != nil {
		return err
	}

	// Write config.yaml
	if err := writeTemplateFile(
		filepath.Join(absPath, "config", "config.yaml"),
		"config.yaml",
		configYamlTemplate,
		nil,
	); err != nil {
		return err
	}

	// Write internal/router/router.go
	if err := writeTemplateFile(
		filepath.Join(absPath, "internal", "router", "router.go"),
		"router.go",
		routerGoTemplate,
		nil,
	); err != nil {
		return err
	}

	fmt.Printf("Created Yantai project %q at %s\n", moduleName, absPath)
	return nil
}

// writeTemplateFile renders tmpl with data and writes the result to path.
func writeTemplateFile(path, name, tmpl string, data interface{}) error {
	t, err := template.New(name).Parse(tmpl)
	if err != nil {
		return fmt.Errorf("parse template %s: %w", name, err)
	}

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer f.Close()

	if err := t.Execute(f, data); err != nil {
		return fmt.Errorf("execute template %s: %w", name, err)
	}
	return nil
}

// containsPathSeparator reports whether s contains a slash or backslash.
func containsPathSeparator(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == '/' || s[i] == '\\' {
			return true
		}
	}
	return false
}
