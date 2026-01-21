package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"venturo-go-skeleton/cmd/codegen/generator"
	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/pkg/database"
)

// @TODO : Remove redundant & legacy code generation scripts

func main() {
	var (
		typ     = flag.String("type", "", "Type to generate: models, feature, service, handler, repository")
		table   = flag.String("table", "", "Table name(s), comma-separated (e.g., users or orders,order_items)")
		feature = flag.String("feature", "", "Feature name (required for --type=feature, service, handler, repository)")
		name    = flag.String("name", "", "Entity name (legacy, use --table instead)")
	)
	flag.Parse()

	// Legacy support
	if *name != "" && *table == "" {
		*table = *name
	}

	if *typ == "" || *table == "" {
		fmt.Println("Usage:")
		fmt.Println("  go run cmd/codegen/main.go --type=models --table=users")
		fmt.Println("  go run cmd/codegen/main.go --type=feature --table=orders,order_items --feature=order")
		fmt.Println("  go run cmd/codegen/main.go --type=service --table=orders,order_items --feature=masters")
		fmt.Println("  go run cmd/codegen/main.go --type=handler --table=orders,order_items --feature=masters")
		fmt.Println("  go run cmd/codegen/main.go --type=repository --table=orders,order_items --feature=masters")
		flag.Usage()
		os.Exit(1)
	}

	if (*typ == "feature" || *typ == "service" || *typ == "handler" || *typ == "repository") && *feature == "" {
		fmt.Printf("Error: --feature is required when --type=%s\n", *typ)
		os.Exit(1)
	}

	// Connect to database
	cfg := config.GetConfig()
	database.InitDatabase(cfg)

	// Generate code (always generate)
	tables := strings.Split(*table, ",")
	for i, t := range tables {
		tables[i] = strings.TrimSpace(t)
	}

	err := generateCode(*typ, tables, *feature)
	if err != nil {
		fmt.Printf("Error generating code: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Successfully generated %s for %s\n", *typ, *table)
}

func generateCode(typ string, tables []string, featureName string) error {
	switch typ {
	case "models":
		return generator.GenerateModelsFromTables(tables)
	case "feature":
		return generator.GenerateFeatureFromTables(tables, featureName)
	case "service":
		return generator.GenerateServiceOnly(tables, featureName)
	case "handler":
		return generator.GenerateHandlerOnly(tables, featureName)
	case "repository":
		return generator.GenerateRepositoryOnly(tables, featureName)
	default:
		return fmt.Errorf("unknown type: %s", typ)
	}
}
