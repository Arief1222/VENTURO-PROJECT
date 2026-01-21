package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"venturo-go-skeleton/cmd/codegen/scanner"
)

func generateFeatureDomainWithRelations(featureName string, schemas map[string]*scanner.TableSchema) error {
	// Create features directory
	featureDir := filepath.Join("features", featureName)
	if err := os.MkdirAll(featureDir, 0755); err != nil {
		return fmt.Errorf("failed to create feature directory: %w", err)
	}

	// Generate domain file for each table using enhanced template
	for tableName, schema := range schemas {
		entityName := tableToStructName(tableName)

		// Use enhanced template data
		data := buildEnhancedTemplateData(schema, entityName, featureName)

		// Read enhanced domain template
		templatePath := filepath.Join("cmd", "codegen", "templates", "domain.tmpl")
		tmpl, err := template.ParseFiles(templatePath)
		if err != nil {
			return fmt.Errorf("failed to parse domain template: %w", err)
		}

		// Use flat structure: domain.{entity}.go
		outputPath := filepath.Join(featureDir, fmt.Sprintf("domain.%s.go", strings.ToLower(entityName)))
		file, err := os.Create(outputPath)
		if err != nil {
			return fmt.Errorf("failed to create domain file: %w", err)
		}
		defer file.Close()

		if err := tmpl.Execute(file, data); err != nil {
			return fmt.Errorf("failed to execute domain template: %w", err)
		}

		fmt.Printf("Generated domain for %s: %s\n", entityName, outputPath)
	}

	return nil
}

func pluralizeEntityName(entityName string) string {
	// Simple pluralization for entity names
	// OrderItem -> Items, Category -> Categories
	if strings.HasSuffix(entityName, "y") {
		return entityName[:len(entityName)-1] + "ies"
	}
	if strings.HasSuffix(entityName, "s") {
		return entityName + "es"
	}
	return entityName + "s"
}

func generateFeatureRepository(featureName string, tables []string) error {
	// Create feature directory (flat structure)
	featureDir := filepath.Join("features", featureName)
	if err := os.MkdirAll(featureDir, 0755); err != nil {
		return fmt.Errorf("failed to create feature directory: %w", err)
	}

	primaryTable := tables[0]
	entityName := tableToStructName(primaryTable)

	// Get schema information for enhanced template data
	schema, err := scanner.ScanTable(primaryTable)
	if err != nil {
		// Fallback to old approach if schema scanning fails
		fmt.Printf("Warning: Could not scan schema for %s, using basic template data: %v\n", primaryTable, err)
		return generateFeatureRepositoryBasic(featureName, tables)
	}

	// Build enhanced template data
	data := buildEnhancedTemplateData(schema, entityName, featureName)

	// Load repository template
	repositoryTemplate := filepath.Join("cmd", "codegen", "templates", "repository.tmpl")

	t, err := template.ParseFiles(repositoryTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse repository template: %w", err)
	}

	outputPath := filepath.Join(featureDir, fmt.Sprintf("repository.%s.go", featureName))
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create repository file: %w", err)
	}
	
	defer file.Close()

	return t.Execute(file, data)
}

// Fallback function for basic template generation
func generateFeatureRepositoryBasic(featureName string, tables []string) error {
	featureDir := filepath.Join("features", featureName)
	primaryTable := tables[0]
	entityName := tableToStructName(primaryTable)

	// Load repository template
	repositoryTemplate := filepath.Join("cmd", "codegen", "templates", "repository.tmpl")
	data := FeatureTemplateData{
		EntityName:        entityName,
		EntityLower:       strings.ToLower(entityName),
		EntityLowerPlural: strings.ToLower(entityName) + "s",
		EntityPlural:      entityName + "s",
		FeatureName:       featureName,
	}

	t, err := template.ParseFiles(repositoryTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse repository template: %w", err)
	}

	outputPath := filepath.Join(featureDir, fmt.Sprintf("repository.%s.go", featureName))
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create repository file: %w", err)
	}
	
	defer file.Close()

	return t.Execute(file, data)
}

func generateFeatureService(featureName string, tables []string) error {
	// Create feature directory (flat structure)
	featureDir := filepath.Join("features", featureName)
	if err := os.MkdirAll(featureDir, 0755); err != nil {
		return fmt.Errorf("failed to create feature directory: %w", err)
	}

	primaryTable := tables[0]
	entityName := tableToStructName(primaryTable)

	// Get schema information for enhanced template data
	schema, err := scanner.ScanTable(primaryTable)
	if err != nil {
		// Fallback to old approach if schema scanning fails
		fmt.Printf("Warning: Could not scan schema for %s, using basic template data: %v\n", primaryTable, err)
		return generateFeatureServiceBasic(featureName, tables)
	}

	// Build enhanced template data
	data := buildEnhancedTemplateData(schema, entityName, featureName)

	// Load service template
	serviceTemplate := filepath.Join("cmd", "codegen", "templates", "service.tmpl")

	t, err := template.ParseFiles(serviceTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse service template: %w", err)
	}

	outputPath := filepath.Join(featureDir, fmt.Sprintf("service.%s.go", featureName))
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create service file: %w", err)
	}
	defer file.Close()

	return t.Execute(file, data)
}

// Fallback function for basic template generation
func generateFeatureServiceBasic(featureName string, tables []string) error {
	featureDir := filepath.Join("features", featureName)
	primaryTable := tables[0]
	entityName := tableToStructName(primaryTable)

	// Load service template
	serviceTemplate := filepath.Join("cmd", "codegen", "templates", "service.tmpl")
	data := FeatureTemplateData{
		EntityName:        entityName,
		EntityLower:       strings.ToLower(entityName),
		EntityLowerPlural: strings.ToLower(entityName) + "s",
		EntityPlural:      entityName + "s",
		FeatureName:       featureName,
	}

	t, err := template.ParseFiles(serviceTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse service template: %w", err)
	}

	outputPath := filepath.Join(featureDir, fmt.Sprintf("service.%s.go", featureName))
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create service file: %w", err)
	}
	defer file.Close()

	return t.Execute(file, data)
}

func generateFeatureHandler(featureName string, tables []string) error {
	// Create feature directory (flat structure)
	featureDir := filepath.Join("features", featureName)
	if err := os.MkdirAll(featureDir, 0755); err != nil {
		return fmt.Errorf("failed to create feature directory: %w", err)
	}

	primaryTable := tables[0]
	entityName := tableToStructName(primaryTable)

	// Get schema information for enhanced template data
	schema, err := scanner.ScanTable(primaryTable)
	if err != nil {
		// Fallback to old approach if schema scanning fails
		fmt.Printf("Warning: Could not scan schema for %s, using basic template data: %v\n", primaryTable, err)
		return generateFeatureHandlerBasic(featureName, tables)
	}

	// Build enhanced template data
	data := buildEnhancedTemplateData(schema, entityName, featureName)

	// Load handler template
	handlerTemplate := filepath.Join("cmd", "codegen", "templates", "handler.tmpl")

	t, err := template.ParseFiles(handlerTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse handler template: %w", err)
	}

	outputPath := filepath.Join(featureDir, fmt.Sprintf("handler.%s.go", featureName))
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create handler file: %w", err)
	}
	defer file.Close()

	return t.Execute(file, data)
}

// Fallback function for basic template generation
func generateFeatureHandlerBasic(featureName string, tables []string) error {
	featureDir := filepath.Join("features", featureName)
	primaryTable := tables[0]
	entityName := tableToStructName(primaryTable)

	// Load handler template
	handlerTemplate := filepath.Join("cmd", "codegen", "templates", "handler.tmpl")
	data := FeatureTemplateData{
		EntityName:        entityName,
		EntityLower:       strings.ToLower(entityName),
		EntityLowerPlural: strings.ToLower(entityName) + "s",
		EntityPlural:      entityName + "s",
		FeatureName:       featureName,
	}

	t, err := template.ParseFiles(handlerTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse handler template: %w", err)
	}

	outputPath := filepath.Join(featureDir, fmt.Sprintf("handler.%s.go", featureName))
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create handler file: %w", err)
	}
	defer file.Close()

	return t.Execute(file, data)
}

func generateFeatureFactory(featureName string, tables []string) error {
	// Create feature directory
	featureDir := filepath.Join("features", featureName)
	if err := os.MkdirAll(featureDir, 0755); err != nil {
		return fmt.Errorf("failed to create feature directory: %w", err)
	}

	primaryTable := tables[0]
	entityName := tableToStructName(primaryTable)

	// Load feature template
	featureTemplate := filepath.Join("cmd", "codegen", "templates", "feature.tmpl")
	data := FeatureTemplateData{
		EntityName:        entityName,
		EntityLower:       strings.ToLower(entityName),
		EntityLowerPlural: strings.ToLower(entityName) + "s",
		EntityPlural:      entityName + "s",
		FeatureName:       featureName,
	}

	t, err := template.ParseFiles(featureTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse feature template: %w", err)
	}

	outputPath := filepath.Join(featureDir, fmt.Sprintf("main.%s.go", featureName))
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create feature file: %w", err)
	}
	defer file.Close()

	return t.Execute(file, data)
}

type FeatureTemplateData struct {
	EntityName        string
	EntityLower       string
	EntityLowerPlural string
	EntityPlural      string
	FeatureName       string
}
