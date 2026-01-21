package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"venturo-go-skeleton/cmd/codegen/scanner"
)

func GenerateModelsFromTables(tables []string) error {
	for _, tableName := range tables {
		// Scan table schema
		schema, err := scanner.ScanTable(tableName)
		if err != nil {
			return fmt.Errorf("failed to scan table '%s': %w", tableName, err)
		}

		// Generate model from schema
		if err := generateModelFromSchema(schema); err != nil {
			return fmt.Errorf("failed to generate model for '%s': %w", tableName, err)
		}

		fmt.Printf("Generated model for table: %s\n", tableName)
	}
	return nil
}

func generateModelFromSchema(schema *scanner.TableSchema) error {
	// Convert table name to struct name (users -> User)
	structName := tableToStructName(schema.Name)

	// Check if model file already exists
	modelsDir := "internal/db/models"
	outputPath := filepath.Join(modelsDir, strings.ToLower(structName)+".go")
	if _, err := os.Stat(outputPath); err == nil {
		fmt.Printf("Model file %s already exists, skipping...\n", outputPath)
		return nil
	}

	// Create models directory if not exists
	if err := os.MkdirAll(modelsDir, 0755); err != nil {
		return fmt.Errorf("failed to create models directory: %w", err)
	}

	// Generate model using template (without Response DTOs)
	tmpl := `package models

import ({{.Imports}}
)

type {{.StructName}} struct {
{{range .Fields}}	{{.Name}} {{.Type}} ` + "`" + `json:"{{.JSONName}}"{{if .Tags}} {{.Tags}}{{end}}` + "`" + `
{{end}}}

{{if .HasUUID}}func ({{.ReceiverName}} *{{.StructName}}) BeforeCreate(tx *gorm.DB) error {
	if {{.ReceiverName}}.ID == uuid.Nil {
		{{.ReceiverName}}.ID = uuid.New()
	}
	return nil
}{{end}}`

	data := buildTemplateData(schema, structName)

	t, err := template.New("model").Parse(tmpl)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	if err := t.Execute(file, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

type ModelTemplateData struct {
	StructName     string
	ReceiverName   string
	Imports        string
	Fields         []FieldData
	ResponseFields []FieldData
	HasUUID        bool
}

type FieldData struct {
	Name     string
	Type     string
	JSONName string
	Tags     string
}

// Enhanced template data structures for hybrid template + schema approach
type EnhancedTemplateData struct {
	// Static boilerplate (existing)
	EntityName        string
	FeatureName       string
	EntityLower       string
	EntityPlural      string
	EntityLowerPlural string // Added missing field

	// Dynamic schema data
	Fields        []SchemaField     // From database introspection
	Relationships []Relationship    // FK detection
	Imports       []string          // Dynamic based on field types
	Methods       []CRUDMethod      // Generated method signatures
	Validations   map[string]string // Field-specific validation rules

	// Additional template data for enhanced functionality
	HasUUIDPrimaryKey  bool          // Whether primary key is UUID
	HasSoftDelete      bool          // Whether table has soft delete (deleted_at)
	HasTimestamps      bool          // Whether table has created_at/updated_at
	SearchableFields   []SchemaField // Fields that can be searched
	RequiresTimeImport bool          // Whether time package import is needed
	RequiresUUIDImport bool          // Whether UUID package import is needed
}

type SchemaField struct {
	Name            string // "UserID", "OrderNumber"
	Type            string // "uuid.UUID", "string"
	JSONName        string // "user_id", "order_number"
	DBName          string // Database column name
	Validation      string // "required", "required,max=100"
	IsCreateField   bool   // Include in CreateRequest?
	IsUpdateField   bool   // Include in UpdateRequest?
	IsResponseField bool   // Include in Response DTO?
	IsRequired      bool   // NOT NULL in DB
	IsPrimaryKey    bool   // Primary key field
	IsTimestamp     bool   // created_at, updated_at, deleted_at
	IsPointerType   bool   // Should be pointer type in update request
	MaxLength       *int64 // For validation rules
}

type Relationship struct {
	Type         string // "belongs_to", "has_many", "has_one"
	TargetTable  string // "users", "orders"
	TargetEntity string // "User", "Order"
	ForeignKey   string // "user_id", "order_id"
	LocalKey     string // "id"
}

type CRUDMethod struct {
	Name        string        // "Create", "Update", "Delete"
	RequestType string        // "CreateOrderRequest", "UpdateOrderRequest"
	Fields      []SchemaField // Fields specific to this method
}

func buildTemplateData(schema *scanner.TableSchema, structName string) ModelTemplateData {
	data := ModelTemplateData{
		StructName:     structName,
		ReceiverName:   strings.ToLower(structName[:1]),
		Fields:         make([]FieldData, 0),
		ResponseFields: make([]FieldData, 0),
	}

	var imports []string
	hasTime := false
	hasUUID := false
	hasGorm := false

	for _, col := range schema.Columns {
		fieldName := columnToFieldName(col.Name)

		field := FieldData{
			Name:     fieldName,
			Type:     col.GoType,
			JSONName: col.Name,
			Tags:     col.Tags,
		}

		// Track imports needed
		if col.GoType == "time.Time" && !hasTime {
			imports = append(imports, `"time"`)
			hasTime = true
		}
		if col.GoType == "uuid.UUID" && !hasUUID {
			imports = append(imports, `"github.com/google/uuid"`)
			hasUUID = true
			data.HasUUID = true
		}
		if strings.Contains(col.Tags, "gorm:") && !hasGorm {
			imports = append(imports, `"gorm.io/gorm"`)
			hasGorm = true
		}

		data.Fields = append(data.Fields, field)

		// Add to response fields (exclude password and deleted_at)
		if col.Name != "password" && col.Name != "deleted_at" {
			data.ResponseFields = append(data.ResponseFields, FieldData{
				Name:     fieldName,
				Type:     col.GoType,
				JSONName: col.Name,
			})
		}
	}

	if len(imports) > 0 {
		data.Imports = "\n\t" + strings.Join(imports, "\n\t") + "\n"
	}

	return data
}

// buildEnhancedTemplateData creates enhanced template data combining static boilerplate with schema introspection
func buildEnhancedTemplateData(schema *scanner.TableSchema, entityName, featureName string) *EnhancedTemplateData {
	data := &EnhancedTemplateData{
		EntityName:        entityName,
		FeatureName:       featureName,
		EntityLower:       strings.ToLower(entityName),
		EntityPlural:      entityName + "s", // Simple pluralization for now
		EntityLowerPlural: strings.ToLower(entityName) + "s",
		Fields:            make([]SchemaField, 0),
		Imports:           make([]string, 0),
		Validations:       make(map[string]string),
		SearchableFields:  make([]SchemaField, 0),
	}

	// Track which imports we need
	importSet := make(map[string]bool)

	// Process each database column into a SchemaField
	for _, col := range schema.Columns {
		fieldName := columnToFieldName(col.Name)

		schemaField := SchemaField{
			Name:         fieldName,
			Type:         col.GoType,
			JSONName:     col.Name,
			DBName:       col.Name,
			IsRequired:   !col.Nullable,
			IsPrimaryKey: col.PrimaryKey,
			IsTimestamp:  isTimestampField(col.Name),
			MaxLength:    col.Length,
		}

		// Check for UUID primary key
		if col.PrimaryKey && strings.Contains(col.GoType, "uuid.UUID") {
			data.HasUUIDPrimaryKey = true
		}

		// Check for soft delete
		if col.Name == "deleted_at" {
			data.HasSoftDelete = true
		}

		// Check for timestamps
		if col.Name == "created_at" || col.Name == "updated_at" {
			data.HasTimestamps = true
		}

		// Determine if field should be included in create/update/response requests
		schemaField.IsCreateField = shouldIncludeInCreateRequest(col)
		schemaField.IsUpdateField = shouldIncludeInUpdateRequest(col)
		schemaField.IsResponseField = shouldIncludeInResponse(col)
		schemaField.IsPointerType = shouldBePointerType(col)

		// Add to searchable fields if it's a text field
		if isSearchableField(col) {
			data.SearchableFields = append(data.SearchableFields, schemaField)
		}

		// Generate validation rules
		schemaField.Validation = generateValidationRules(col)
		if schemaField.Validation != "" {
			data.Validations[fieldName] = schemaField.Validation
		}

		// Track imports needed for this field type
		addRequiredImports(col.GoType, importSet)

		data.Fields = append(data.Fields, schemaField)
	}

	// Set import flags
	data.RequiresTimeImport = importSet["time"]
	data.RequiresUUIDImport = importSet["github.com/google/uuid"]

	// Convert import set to slice
	for imp := range importSet {
		data.Imports = append(data.Imports, imp)
	}

	// Generate CRUD methods based on fields
	data.Methods = generateCRUDMethods(data.Fields, entityName)

	// Detect relationships (if schema has relationship info)
	data.Relationships = buildRelationships(schema.Relationships)

	return data
}

// Helper functions for buildEnhancedTemplateData

func isTimestampField(columnName string) bool {
	timestampFields := []string{"created_at", "updated_at", "deleted_at"}
	for _, field := range timestampFields {
		if columnName == field {
			return true
		}
	}
	return false
}

func shouldIncludeInCreateRequest(col scanner.ColumnInfo) bool {
	// Exclude auto-generated fields from create requests
	excludeFromCreate := []string{"id", "created_at", "updated_at", "deleted_at"}
	for _, excluded := range excludeFromCreate {
		if col.Name == excluded {
			return false
		}
	}
	return true
}

func shouldIncludeInUpdateRequest(col scanner.ColumnInfo) bool {
	// Exclude immutable fields from update requests
	excludeFromUpdate := []string{"id", "created_at", "deleted_at"}
	for _, excluded := range excludeFromUpdate {
		if col.Name == excluded {
			return false
		}
	}
	return true
}

func shouldIncludeInResponse(col scanner.ColumnInfo) bool {
	// Exclude sensitive fields from response
	excludeFromResponse := []string{"password"}
	for _, excluded := range excludeFromResponse {
		if strings.Contains(strings.ToLower(col.Name), excluded) {
			return false
		}
	}

	// Exclude soft delete field from response
	if col.Name == "deleted_at" {
		return false
	}

	// Include all other fields in response
	return true
}

func generateValidationRules(col scanner.ColumnInfo) string {
	var rules []string

	// Required validation for non-nullable fields (except auto-generated)
	if !col.Nullable && !isTimestampField(col.Name) && col.Name != "id" {
		rules = append(rules, "required")
	}

	// String length validation
	if col.Length != nil && (col.Type == "varchar" || col.Type == "char") {
		rules = append(rules, fmt.Sprintf("max=%d", *col.Length))
	}

	// UUID validation for UUID fields
	if col.GoType == "uuid.UUID" {
		rules = append(rules, "uuid")
	}

	// Email validation for email fields
	if col.Name == "email" {
		rules = append(rules, "email")
	}

	if len(rules) > 0 {
		return strings.Join(rules, ",")
	}
	return ""
}

func addRequiredImports(goType string, importSet map[string]bool) {
	switch goType {
	case "time.Time":
		importSet["\"time\""] = true
	case "uuid.UUID":
		importSet["\"github.com/google/uuid\""] = true
	case "*time.Time":
		importSet["\"time\""] = true
	}
}

// isSearchableField determines if a field should be included in search functionality
func isSearchableField(col scanner.ColumnInfo) bool {
	// Include text-based fields that are commonly searched
	colTypeUpper := strings.ToUpper(col.Type)
	fieldName := strings.ToLower(col.Name)

	// Include string types
	if strings.Contains(colTypeUpper, "VARCHAR") ||
		strings.Contains(colTypeUpper, "CHAR") ||
		strings.Contains(colTypeUpper, "TEXT") {
		// Exclude password and other sensitive fields
		if strings.Contains(fieldName, "password") ||
			strings.Contains(fieldName, "token") ||
			strings.Contains(fieldName, "secret") {
			return false
		}
		return true
	}

	return false
}

func generateCRUDMethods(fields []SchemaField, entityName string) []CRUDMethod {
	var methods []CRUDMethod

	// Create method - fields that should be in create request
	createFields := make([]SchemaField, 0)
	for _, field := range fields {
		if field.IsCreateField {
			createFields = append(createFields, field)
		}
	}
	if len(createFields) > 0 {
		methods = append(methods, CRUDMethod{
			Name:        "Create",
			RequestType: fmt.Sprintf("Create%sRequest", entityName),
			Fields:      createFields,
		})
	}

	// Update method - fields that should be in update request
	updateFields := make([]SchemaField, 0)
	for _, field := range fields {
		if field.IsUpdateField {
			updateFields = append(updateFields, field)
		}
	}
	if len(updateFields) > 0 {
		methods = append(methods, CRUDMethod{
			Name:        "Update",
			RequestType: fmt.Sprintf("Update%sRequest", entityName),
			Fields:      updateFields,
		})
	}

	return methods
}

func buildRelationships(relationshipInfos []scanner.RelationshipInfo) []Relationship {
	relationships := make([]Relationship, len(relationshipInfos))
	for i, rel := range relationshipInfos {
		relationships[i] = Relationship{
			Type:         rel.Type,
			TargetTable:  rel.RelatedTable,
			TargetEntity: tableToStructName(rel.RelatedTable),
			ForeignKey:   rel.ForeignKey,
			LocalKey:     rel.LocalKey,
		}
	}
	return relationships
}

func capitalizeFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}

func tableToStructName(tableName string) string {
	// users -> User, order_items -> OrderItem
	parts := strings.Split(tableName, "_")
	for i, part := range parts {
		parts[i] = capitalizeFirst(part)
	}
	result := strings.Join(parts, "")

	// Remove trailing 's' for plural tables
	if strings.HasSuffix(result, "s") && len(result) > 1 {
		result = result[:len(result)-1]
	}

	return result
}

func columnToFieldName(columnName string) string {
	// user_id -> UserID, created_at -> CreatedAt
	parts := strings.Split(columnName, "_")
	for i, part := range parts {
		parts[i] = capitalizeFirst(part)
	}
	result := strings.Join(parts, "")

	// Special case: "id" should be "ID" (Go convention)
	if result == "Id" {
		return "ID"
	}
	// Handle compound IDs: UserId -> UserID, OrderId -> OrderID
	if strings.HasSuffix(result, "Id") {
		return result[:len(result)-2] + "ID"
	}

	return result
}

func GenerateFeatureFromTables(tables []string, featureName string) error {
	// Step 1: Generate models if not exist
	for _, tableName := range tables {
		schema, err := scanner.ScanTable(tableName)
		if err != nil {
			return fmt.Errorf("failed to scan table '%s': %w", tableName, err)
		}

		structName := tableToStructName(schema.Name)
		modelsDir := "internal/db/models"
		outputPath := filepath.Join(modelsDir, strings.ToLower(structName)+".go")

		// Generate model if not exists
		if _, err := os.Stat(outputPath); os.IsNotExist(err) {
			if err := generateModelFromSchema(schema); err != nil {
				return fmt.Errorf("failed to generate model for '%s': %w", tableName, err)
			}
			fmt.Printf("Generated model for table: %s\n", tableName)
		}
	}

	// Step 2: Generate feature components
	// Use database schema introspection instead of static template
	schemas, err := scanner.ScanMultipleTables(tables)
	if err != nil {
		return fmt.Errorf("failed to scan tables for domain generation: %w", err)
	}

	if err := generateFeatureDomainWithRelations(featureName, schemas); err != nil {
		return fmt.Errorf("failed to generate domain: %w", err)
	}

	if err := generateFeatureRepository(featureName, tables); err != nil {
		return fmt.Errorf("failed to generate repository: %w", err)
	}

	if err := generateFeatureService(featureName, tables); err != nil {
		return fmt.Errorf("failed to generate service: %w", err)
	}

	if err := generateFeatureHandler(featureName, tables); err != nil {
		return fmt.Errorf("failed to generate handler: %w", err)
	}

	if err := generateFeatureFactory(featureName, tables); err != nil {
		return fmt.Errorf("failed to generate feature factory: %w", err)
	}

	return nil
}

func GenerateServiceOnly(tables []string, featureName string) error {
	// 1. Validate all tables exist
	for _, tableName := range tables {
		if _, err := scanner.ScanTable(tableName); err != nil {
			return fmt.Errorf("table '%s' not found: %w", tableName, err)
		}
	}

	// 2. Check/create feature directory
	featureDir := filepath.Join("features", featureName)
	if err := os.MkdirAll(featureDir, 0755); err != nil {
		return fmt.Errorf("failed to create feature directory: %w", err)
	}

	// 3. Check service file doesn't exist (file protection)
	serviceFile := filepath.Join(featureDir, fmt.Sprintf("service.%s.go", featureName))
	if _, err := os.Stat(serviceFile); err == nil {
		return fmt.Errorf("service file already exists: %s", serviceFile)
	}

	// 4. Generate service file
	primaryTable := tables[0]
	schema, err := scanner.ScanTable(primaryTable)
	if err != nil {
		return fmt.Errorf("failed to scan table '%s': %w", primaryTable, err)
	}

	entityName := tableToStructName(primaryTable)
	if err := generateSingleServiceFile(featureDir, entityName, schema, featureName); err != nil {
		return fmt.Errorf("failed to generate service for '%s': %w", entityName, err)
	}

	fmt.Printf("Generated service file: service.%s.go\n", featureName)

	return nil
}

func generateSingleServiceFile(featureDir, entityName string, schema *scanner.TableSchema, featureName string) error {
	tmpl := `package {{.FeatureName}}

import (
	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/internal/db/models"

	"github.com/google/uuid"
)

type {{.EntityName}}ServiceInterface interface {
	Create(req Create{{.EntityName}}Request) (*models.{{.EntityName}}, error)
	GetByID(id uuid.UUID) (*models.{{.EntityName}}, error)
	GetAll() ([]models.{{.EntityName}}, error)
	Update(id uuid.UUID, req Update{{.EntityName}}Request) (*models.{{.EntityName}}, error)
	Delete(id uuid.UUID) error
}

type {{.EntityName}}Service struct {
	repo {{.EntityName}}RepositoryInterface
	cfg  *config.Config
}

func New{{.EntityName}}Service(repo {{.EntityName}}RepositoryInterface, cfg *config.Config) {{.EntityName}}ServiceInterface {
	return &{{.EntityName}}Service{
		repo: repo,
		cfg:  cfg,
	}
}

func (s *{{.EntityName}}Service) Create(req Create{{.EntityName}}Request) (*models.{{.EntityName}}, error) {
	{{.EntityLower}} := req.ToModel()

	if err := s.repo.Create({{.EntityLower}}); err != nil {
		return nil, err
	}

	return {{.EntityLower}}, nil
}

func (s *{{.EntityName}}Service) GetByID(id uuid.UUID) (*models.{{.EntityName}}, error) {
	return s.repo.GetByID(id)
}

func (s *{{.EntityName}}Service) GetAll() ([]models.{{.EntityName}}, error) {
	return s.repo.GetAll()
}

func (s *{{.EntityName}}Service) Update(id uuid.UUID, req Update{{.EntityName}}Request) (*models.{{.EntityName}}, error) {
	{{.EntityLower}}, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	req.UpdateModel({{.EntityLower}})

	if err := s.repo.Update({{.EntityLower}}); err != nil {
		return nil, err
	}

	return {{.EntityLower}}, nil
}

func (s *{{.EntityName}}Service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
`

	data := struct {
		EntityName  string
		EntityLower string
		FeatureName string
	}{
		EntityName:  entityName,
		EntityLower: strings.ToLower(entityName),
		FeatureName: featureName,
	}

	t, err := template.New("service").Parse(tmpl)
	if err != nil {
		return fmt.Errorf("failed to parse service template: %w", err)
	}

	serviceFile := filepath.Join(featureDir, fmt.Sprintf("service.%s.go", featureName))
	file, err := os.Create(serviceFile)
	if err != nil {
		return fmt.Errorf("failed to create service file: %w", err)
	}
	defer file.Close()

	if err := t.Execute(file, data); err != nil {
		return fmt.Errorf("failed to execute service template: %w", err)
	}

	return nil
}

func GenerateHandlerOnly(tables []string, featureName string) error {
	// 1. Validate all tables exist
	for _, tableName := range tables {
		if _, err := scanner.ScanTable(tableName); err != nil {
			return fmt.Errorf("table '%s' not found: %w", tableName, err)
		}
	}

	// 2. Check/create feature directory
	featureDir := filepath.Join("features", featureName)
	if err := os.MkdirAll(featureDir, 0755); err != nil {
		return fmt.Errorf("failed to create feature directory: %w", err)
	}

	// 3. Check handler file doesn't exist (file protection)
	handlerFile := filepath.Join(featureDir, fmt.Sprintf("handler.%s.go", featureName))
	if _, err := os.Stat(handlerFile); err == nil {
		return fmt.Errorf("handler file already exists: %s", handlerFile)
	}

	// 4. Generate handler file
	primaryTable := tables[0]
	schema, err := scanner.ScanTable(primaryTable)
	if err != nil {
		return fmt.Errorf("failed to scan table '%s': %w", primaryTable, err)
	}

	entityName := tableToStructName(primaryTable)
	if err := generateSingleHandlerFile(featureDir, entityName, schema, featureName); err != nil {
		return fmt.Errorf("failed to generate handler for '%s': %w", entityName, err)
	}

	fmt.Printf("Generated handler file: handler.%s.go\n", featureName)

	return nil
}

func generateSingleHandlerFile(featureDir, entityName string, schema *scanner.TableSchema, featureName string) error {
	tmpl := `package {{.FeatureName}}

import (
	"net/http"
	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/internal/db/models"
	httputils "venturo-go-skeleton/pkg/http"
	"venturo-go-skeleton/pkg/validator"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type {{.EntityName}}Handler struct {
	service   {{.EntityName}}ServiceInterface
	cfg       *config.Config
	validator *validator.Validator
}

func New{{.EntityName}}Handler(service {{.EntityName}}ServiceInterface, cfg *config.Config) *{{.EntityName}}Handler {
	return &{{.EntityName}}Handler{
		service:   service,
		cfg:       cfg,
		validator: validator.New(),
	}
}

func (h *{{.EntityName}}Handler) Create(c *gin.Context) {
	var req Create{{.EntityName}}Request

	if err := httputils.BindAndValidate(c, h.validator, &req); err != nil {
		return
	}

	{{.EntityLower}}, err := h.service.Create(req)
	if err != nil {
		httputils.ResponseServiceError(c, err, "Failed to create {{.EntityLower}}")
		return
	}

	httputils.SuccessResponse(c, http.StatusCreated, "{{.EntityName}} created successfully", {{.EntityName}}Response{}.FromModel({{.EntityLower}}))
}

func (h *{{.EntityName}}Handler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httputils.ErrorResponse(c, http.StatusBadRequest, "Invalid {{.EntityLower}} ID")
		return
	}

	{{.EntityLower}}, err := h.service.GetByID(id)
	if err != nil {
		httputils.ResponseServiceError(c, err, "{{.EntityName}} not found")
		return
	}

	httputils.SuccessResponse(c, http.StatusOK, "{{.EntityName}} retrieved successfully", {{.EntityName}}Response{}.FromModel({{.EntityLower}}))
}

func (h *{{.EntityName}}Handler) GetAll(c *gin.Context) {
	{{.EntityLowerPlural}}, err := h.service.GetAll()
	if err != nil {
		httputils.ResponseServiceError(c, err, "Failed to get {{.EntityLowerPlural}}")
		return
	}

	var responses []{{.EntityName}}Response
	for _, {{.EntityLower}} := range {{.EntityLowerPlural}} {
		responses = append(responses, {{.EntityName}}Response{}.FromModel(&{{.EntityLower}}))
	}

	httputils.SuccessResponse(c, http.StatusOK, "{{.EntityPlural}} retrieved successfully", responses)
}

func (h *{{.EntityName}}Handler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httputils.ErrorResponse(c, http.StatusBadRequest, "Invalid {{.EntityLower}} ID")
		return
	}

	var req Update{{.EntityName}}Request
	if err := httputils.BindAndValidate(c, h.validator, &req); err != nil {
		return
	}

	{{.EntityLower}}, err := h.service.Update(id, req)
	if err != nil {
		httputils.ResponseServiceError(c, err, "Failed to update {{.EntityLower}}")
		return
	}

	httputils.SuccessResponse(c, http.StatusOK, "{{.EntityName}} updated successfully", {{.EntityName}}Response{}.FromModel({{.EntityLower}}))
}

func (h *{{.EntityName}}Handler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httputils.ErrorResponse(c, http.StatusBadRequest, "Invalid {{.EntityLower}} ID")
		return
	}

	err = h.service.Delete(id)
	if err != nil {
		httputils.ResponseServiceError(c, err, "Failed to delete {{.EntityLower}}")
		return
	}

	httputils.SuccessResponse(c, http.StatusOK, "{{.EntityName}} deleted successfully", nil)
}
`

	data := struct {
		EntityName        string
		EntityLower       string
		EntityLowerPlural string
		EntityPlural      string
		FeatureName       string
	}{
		EntityName:        entityName,
		EntityLower:       strings.ToLower(entityName),
		EntityLowerPlural: strings.ToLower(entityName) + "s",
		EntityPlural:      entityName + "s",
		FeatureName:       featureName,
	}

	t, err := template.New("handler").Parse(tmpl)
	if err != nil {
		return fmt.Errorf("failed to parse handler template: %w", err)
	}

	handlerFile := filepath.Join(featureDir, fmt.Sprintf("handler.%s.go", featureName))
	file, err := os.Create(handlerFile)
	if err != nil {
		return fmt.Errorf("failed to create handler file: %w", err)
	}
	defer file.Close()

	if err := t.Execute(file, data); err != nil {
		return fmt.Errorf("failed to execute handler template: %w", err)
	}

	return nil
}

func GenerateRepositoryOnly(tables []string, featureName string) error {
	// 1. Validate all tables exist
	for _, tableName := range tables {
		if _, err := scanner.ScanTable(tableName); err != nil {
			return fmt.Errorf("table '%s' not found: %w", tableName, err)
		}
	}

	// 2. Check/create feature directory
	featureDir := filepath.Join("features", featureName)
	if err := os.MkdirAll(featureDir, 0755); err != nil {
		return fmt.Errorf("failed to create feature directory: %w", err)
	}

	// 3. Check repository file doesn't exist (file protection)
	repoFile := filepath.Join(featureDir, fmt.Sprintf("repository.%s.go", featureName))
	if _, err := os.Stat(repoFile); err == nil {
		return fmt.Errorf("repository file already exists: %s", repoFile)
	}

	// 4. Generate repository file
	primaryTable := tables[0]
	schema, err := scanner.ScanTable(primaryTable)
	if err != nil {
		return fmt.Errorf("failed to scan table '%s': %w", primaryTable, err)
	}

	entityName := tableToStructName(primaryTable)
	if err := generateSingleRepositoryFile(featureDir, entityName, schema, featureName); err != nil {
		return fmt.Errorf("failed to generate repository for '%s': %w", entityName, err)
	}

	fmt.Printf("Generated repository file: repository.%s.go\n", featureName)

	return nil
}

func generateSingleRepositoryFile(featureDir, entityName string, schema *scanner.TableSchema, featureName string) error {
	tmpl := `package {{.FeatureName}}

import (
	"venturo-go-skeleton/internal/db/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type {{.EntityName}}RepositoryInterface interface {
	Create({{.EntityLower}} *models.{{.EntityName}}) error
	GetByID(id uuid.UUID) (*models.{{.EntityName}}, error)
	GetAll() ([]models.{{.EntityName}}, error)
	Update({{.EntityLower}} *models.{{.EntityName}}) error
	Delete(id uuid.UUID) error
}

type {{.EntityName}}Repository struct {
	db *gorm.DB
}

func New{{.EntityName}}Repository(db *gorm.DB) {{.EntityName}}RepositoryInterface {
	return &{{.EntityName}}Repository{
		db: db,
	}
}

func (r *{{.EntityName}}Repository) Create({{.EntityLower}} *models.{{.EntityName}}) error {
	return r.db.Create({{.EntityLower}}).Error
}

func (r *{{.EntityName}}Repository) GetByID(id uuid.UUID) (*models.{{.EntityName}}, error) {
	var {{.EntityLower}} models.{{.EntityName}}
	err := r.db.Where("id = ?", id).First(&{{.EntityLower}}).Error
	if err != nil {
		return nil, err
	}
	return &{{.EntityLower}}, nil
}

func (r *{{.EntityName}}Repository) GetAll() ([]models.{{.EntityName}}, error) {
	var {{.EntityLowerPlural}} []models.{{.EntityName}}
	err := r.db.Find(&{{.EntityLowerPlural}}).Error
	return {{.EntityLowerPlural}}, err
}

func (r *{{.EntityName}}Repository) Update({{.EntityLower}} *models.{{.EntityName}}) error {
	return r.db.Save({{.EntityLower}}).Error
}

func (r *{{.EntityName}}Repository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.{{.EntityName}}{}, id).Error
}
`

	data := struct {
		EntityName        string
		EntityLower       string
		EntityLowerPlural string
		FeatureName       string
	}{
		EntityName:        entityName,
		EntityLower:       strings.ToLower(entityName),
		EntityLowerPlural: strings.ToLower(entityName) + "s",
		FeatureName:       featureName,
	}

	t, err := template.New("repository").Parse(tmpl)
	if err != nil {
		return fmt.Errorf("failed to parse repository template: %w", err)
	}

	repoFile := filepath.Join(featureDir, fmt.Sprintf("repository.%s.go", featureName))
	file, err := os.Create(repoFile)
	if err != nil {
		return fmt.Errorf("failed to create repository file: %w", err)
	}
	defer file.Close()

	if err := t.Execute(file, data); err != nil {
		return fmt.Errorf("failed to execute repository template: %w", err)
	}

	return nil
}

func shouldBePointerType(col scanner.ColumnInfo) bool {
	// For update requests, nullable fields and certain types should be pointers
	// to distinguish between "not set" (nil) and "set to zero value"
	if col.Nullable {
		return true
	}

	// Even non-nullable fields in update requests should be pointers
	// so we can detect if they were intentionally set
	excludeFromPointer := []string{"id", "created_at", "updated_at", "deleted_at"}
	for _, excluded := range excludeFromPointer {
		if col.Name == excluded {
			return false
		}
	}

	return true
}
