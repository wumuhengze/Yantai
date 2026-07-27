package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"github.com/spf13/cobra"
)

// ---------------------------------------------------------------------------
// Field type helpers
// ---------------------------------------------------------------------------

// fieldDef holds info about a single model field parsed from --fields.
type fieldDef struct {
	Name      string // PascalCase Go field name
	Type      string // Go type (string, int, float64, bool)
	JSONName  string // lowerCamelCase JSON tag
	ColumnName string // snake_case column name
	SQLType   string // SQL column type
	SQLDefault string // SQL default value (empty = no default)
}

// goTypeToSQL maps Go types to SQLite column types.
var goTypeToSQL = map[string]string{
	"string":  "TEXT",
	"int":     "INTEGER",
	"int8":    "INTEGER",
	"int16":   "INTEGER",
	"int32":   "INTEGER",
	"int64":   "INTEGER",
	"float32": "REAL",
	"float64": "REAL",
	"bool":    "BOOLEAN",
	"time":    "DATETIME",
}

// parseFields parses a comma-separated list of "name:type" pairs.
func parseFields(raw string) ([]fieldDef, error) {
	if raw == "" {
		return nil, fmt.Errorf("--fields is required")
	}

	var fields []fieldDef
	parts := strings.Split(raw, ",")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		pair := strings.SplitN(p, ":", 2)
		if len(pair) != 2 {
			return nil, fmt.Errorf("invalid field format %q: expected name:type", p)
		}

		name := strings.TrimSpace(pair[0])
		goType := strings.TrimSpace(pair[1])

		if name == "" || goType == "" {
			return nil, fmt.Errorf("field name and type must not be empty in %q", p)
		}

		sqlType, ok := goTypeToSQL[goType]
		if !ok {
			// Fall back to TEXT for unknown types.
			sqlType = "TEXT"
		}

		fd := fieldDef{
			Name:       toPascalCase(name),
			Type:       goType,
			JSONName:   toLowerCamelCase(name),
			ColumnName: toSnakeCase(name),
			SQLType:    sqlType,
		}

		// Set a sensible default for booleans.
		if goType == "bool" {
			fd.SQLDefault = "0"
		}

		fields = append(fields, fd)
	}

	if len(fields) == 0 {
		return nil, fmt.Errorf("no valid fields found in %q", raw)
	}

	return fields, nil
}

// ---------------------------------------------------------------------------
// Name helpers
// ---------------------------------------------------------------------------

// toPascalCase converts snake_case or lowercase to PascalCase.
// Examples: "user_name" -> "UserName", "email" -> "Email"
func toPascalCase(s string) string {
	parts := strings.Split(s, "_")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "")
}

// toLowerCamelCase converts snake_case to lowerCamelCase.
// Examples: "user_name" -> "userName", "email" -> "email"
func toLowerCamelCase(s string) string {
	parts := strings.Split(s, "_")
	for i, p := range parts {
		if i > 0 && len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "")
}

// toSnakeCase converts PascalCase or mixedCase to snake_case.
// Examples: "UserName" -> "user_name", "userName" -> "user_name"
func toSnakeCase(s string) string {
	var result []rune
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				result = append(result, '_')
			}
			result = append(result, r+('a'-'A'))
		} else {
			result = append(result, r)
		}
	}
	return string(result)
}

// pluralize adds a simple plural suffix.
func pluralize(s string) string {
	return s + "s"
}

// ---------------------------------------------------------------------------
// Module-path detection
// ---------------------------------------------------------------------------

// detectModule reads the go.mod in the current or parent directories.
func detectModule() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}

	for {
		gm := filepath.Join(dir, "go.mod")
		data, err := os.ReadFile(gm)
		if err == nil {
			// The first line is "module <path>"
			line := string(data)
			if idx := strings.Index(line, "\n"); idx >= 0 {
				line = line[:idx]
			}
			line = strings.TrimSpace(line)
			const prefix = "module "
			if strings.HasPrefix(line, prefix) {
				return strings.TrimSpace(line[len(prefix):]), nil
			}
			return "", fmt.Errorf("malformed go.mod: first line is not 'module ...'")
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found in current or parent directories")
		}
		dir = parent
	}
}

// ---------------------------------------------------------------------------
// Templates for resource generation
// ---------------------------------------------------------------------------

// resourceTmplData is passed to the resource templates.
type resourceTmplData struct {
	Module      string
	Name        string // PascalCase singular (User)
	NameLower   string // lowerCamelCase singular (user)
	TableName   string // snake_case plural (users)
	Fields      string // rendered field lines for the model struct
	SQLColumns  string // rendered column lines for SQL
	RawFields   []fieldDef
}

// buildResourceData assembles the template data for a resource.
func buildResourceData(module, name string, fields []fieldDef) resourceTmplData {
	var modelFields, sqlCols strings.Builder

	// Model struct fields
	for i, f := range fields {
		if i > 0 {
			modelFields.WriteString("\n")
		}
		tmpl := template.Must(template.New("field").Parse(modelFieldTemplate))
		if err := tmpl.Execute(&modelFields, map[string]string{
			"Name":     f.Name,
			"Type":     f.Type,
			"JSONName": f.JSONName,
		}); err != nil {
			// Should never happen with a hard-coded template.
			panic(err)
		}
	}

	// SQL column lines
	for i, f := range fields {
		if i > 0 {
			sqlCols.WriteString("\n    ")
		}
		if f.SQLDefault != "" {
			fmt.Fprintf(&sqlCols, "%s %s DEFAULT %s,", f.ColumnName, f.SQLType, f.SQLDefault)
		} else {
			fmt.Fprintf(&sqlCols, "%s %s NOT NULL,", f.ColumnName, f.SQLType)
		}
	}

	data := resourceTmplData{
		Module:     module,
		Name:       toPascalCase(name),
		NameLower:  toLowerCamelCase(name),
		TableName:  pluralize(toSnakeCase(name)),
		Fields:     modelFields.String(),
		SQLColumns: sqlCols.String(),
		RawFields:  fields,
	}
	return data
}

// ---------------------------------------------------------------------------
// File-writing helpers
// ---------------------------------------------------------------------------

// writeResourceFile renders a template with data and writes to path.
func writeResourceFile(path, name, tmpl string, data interface{}) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create directory %s: %w", dir, err)
	}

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

// ---------------------------------------------------------------------------
// Cobra commands
// ---------------------------------------------------------------------------

// generateCmd is the `yantai generate` parent command.
var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate code and migrations",
	Long: `Generate CRUD resources and database migration files for a Yantai project.

Examples:
  yantai generate resource user --fields name:string,email:string,age:int
  yantai generate migration add_user_table`,
}

// resourceCmd is `yantai generate resource`.
var resourceCmd = &cobra.Command{
	Use:   "resource <name>",
	Short: "Generate CRUD resource files",
	Long: `Generates model, handler, service, and migration files for a new resource.

Fields are specified as a comma-separated list of name:type pairs.
Supported types: string, int, int64, float64, bool, time.

Example:
  yantai generate resource user --fields name:string,email:string,age:int`,
	Args: cobra.ExactArgs(1),
	RunE: runGenerateResource,
}

// migrationCmd is `yantai generate migration`.
var migrationCmd = &cobra.Command{
	Use:   "migration <name>",
	Short: "Generate migration files",
	Long: `Creates timestamped up/down SQL migration files.

Examples:
  yantai generate migration add_user_table
  yantai generate migration create_orders_table`,
	Args: cobra.ExactArgs(1),
	RunE: runGenerateMigration,
}

var fieldsFlag string

func init() {
	generateCmd.AddCommand(resourceCmd)
	generateCmd.AddCommand(migrationCmd)
	resourceCmd.Flags().StringVar(&fieldsFlag, "fields", "", "Comma-separated list of name:type pairs (required)")
}

// runGenerateResource implements `yantai generate resource`.
func runGenerateResource(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Detect project module path from go.mod.
	module, err := detectModule()
	if err != nil {
		return fmt.Errorf("cannot detect project module (run from project root): %w", err)
	}

	// Parse --fields.
	fields, err := parseFields(fieldsFlag)
	if err != nil {
		return fmt.Errorf("parse --fields: %w", err)
	}

	data := buildResourceData(module, name, fields)
	cwd, _ := os.Getwd()

	// 1. Model
	modelPath := filepath.Join(cwd, "internal", "model", fmt.Sprintf("%s.go", toSnakeCase(name)))
	if err := writeResourceFile(modelPath, "model", modelTemplate, data); err != nil {
		return err
	}
	fmt.Printf("  created %s\n", modelPath)

	// 2. Service
	servicePath := filepath.Join(cwd, "internal", "service", fmt.Sprintf("%s_service.go", toSnakeCase(name)))
	if err := writeResourceFile(servicePath, "service", serviceTemplate, data); err != nil {
		return err
	}
	fmt.Printf("  created %s\n", servicePath)

	// 3. Handler
	handlerPath := filepath.Join(cwd, "internal", "handler", fmt.Sprintf("%s_handler.go", toSnakeCase(name)))
	if err := writeResourceFile(handlerPath, "handler", handlerTemplate, data); err != nil {
		return err
	}
	fmt.Printf("  created %s\n", handlerPath)

	// 4. Migration up
	upPath := filepath.Join(cwd, "migrations", fmt.Sprintf("000001_create_%s.up.sql", data.TableName))
	if err := writeResourceFile(upPath, "up", migrationUpTemplate, data); err != nil {
		return err
	}
	fmt.Printf("  created %s\n", upPath)

	// 5. Migration down
	downPath := filepath.Join(cwd, "migrations", fmt.Sprintf("000001_create_%s.down.sql", data.TableName))
	downContent := fmt.Sprintf("DROP TABLE IF EXISTS %s;\n", data.TableName)
	if err := os.WriteFile(downPath, []byte(downContent), 0644); err != nil {
		return fmt.Errorf("write %s: %w", downPath, err)
	}
	fmt.Printf("  created %s\n", downPath)

	fmt.Printf("Generated resource %q for module %s\n", name, module)
	return nil
}

// runGenerateMigration implements `yantai generate migration`.
func runGenerateMigration(cmd *cobra.Command, args []string) error {
	name := args[0]
	ts := time.Now().Format("20060102150405")

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	migrationsDir := filepath.Join(cwd, "migrations")
	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		return fmt.Errorf("create migrations directory: %w", err)
	}

	data := map[string]string{
		"Name":      name,
		"Timestamp": ts,
	}

	// Up migration
	upPath := filepath.Join(migrationsDir, fmt.Sprintf("%s_%s.up.sql", ts, name))
	if err := writeResourceFile(upPath, "up", migrationUpSQL, data); err != nil {
		return err
	}
	fmt.Printf("  created %s\n", upPath)

	// Down migration
	downPath := filepath.Join(migrationsDir, fmt.Sprintf("%s_%s.down.sql", ts, name))
	if err := writeResourceFile(downPath, "down", migrationDownSQL, data); err != nil {
		return err
	}
	fmt.Printf("  created %s\n", downPath)

	return nil
}
