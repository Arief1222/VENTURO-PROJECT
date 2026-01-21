package scanner

import (
	"fmt"
	"strings"

	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/pkg/database"

	"gorm.io/gorm"
)

type TableSchema struct {
	Name          string
	Columns       []ColumnInfo
	Relationships []RelationshipInfo
}

type RelationshipInfo struct {
	Type             string // "many_to_one", "one_to_many"
	Column           string // Local column (for many_to_one)
	RelatedTable     string // Target table
	ForeignKey       string // FK column in related table (for one_to_many)
	LocalKey         string // Usually "id"
	ReferencedColumn string // Usually "id"
}

type ColumnInfo struct {
	Name       string
	Type       string
	GoType     string
	Nullable   bool
	Default    *string
	PrimaryKey bool
	Tags       string
	Length     *int64 // Column length for varchar/char types
}

func ScanTable(tableName string) (*TableSchema, error) {
	return ScanTableWithRelations(tableName, []string{tableName})
}

func ScanMultipleTables(tableNames []string) (map[string]*TableSchema, error) {
	schemas := make(map[string]*TableSchema)

	for _, tableName := range tableNames {
		schema, err := ScanTableWithRelations(tableName, tableNames)
		if err != nil {
			return nil, fmt.Errorf("failed to scan table %s: %w", tableName, err)
		}
		schemas[tableName] = schema
	}

	return schemas, nil
}

func ScanTableWithRelations(tableName string, allTables []string) (*TableSchema, error) {
	db := database.GetDB()

	// Check if table exists
	if !db.Migrator().HasTable(tableName) {
		return nil, fmt.Errorf("table '%s' not found", tableName)
	}

	// Get column types
	columnTypes, err := db.Migrator().ColumnTypes(tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to get column types: %w", err)
	}

	schema := &TableSchema{
		Name:          tableName,
		Columns:       make([]ColumnInfo, 0, len(columnTypes)),
		Relationships: make([]RelationshipInfo, 0),
	}

	for _, col := range columnTypes {
		colInfo := ColumnInfo{
			Name:       col.Name(),
			Type:       col.DatabaseTypeName(),
			Nullable:   nullable(col),
			PrimaryKey: primaryKey(col),
		}

		// Capture column length if available
		if length, ok := col.Length(); ok {
			colInfo.Length = &length
		}

		// Convert database type to Go type
		cfg := config.GetConfig()
		colInfo.GoType = mapDatabaseTypeToGo(colInfo.Type, cfg.Database.Driver)
		colInfo.Tags = buildGORMTags(colInfo)

		schema.Columns = append(schema.Columns, colInfo)
	}

	// Detect relationships
	schema.Relationships = detectRelationships(tableName, schema.Columns, allTables)

	return schema, nil
}

func mapDatabaseTypeToGo(dbType string, driver string) string {
	dbType = strings.ToUpper(dbType)

	switch driver {
	case "postgres":
		return mapPostgreSQLTypeToGo(dbType)
	case "mysql":
		return mapMySQLTypeToGo(dbType)
	default:
		return "string" // Default fallback
	}
}

func mapMySQLTypeToGo(mysqlType string) string {
	switch {
	case strings.Contains(mysqlType, "CHAR(36)"):
		return "uuid.UUID"
	case strings.Contains(mysqlType, "VARCHAR"):
		return "string"
	case strings.Contains(mysqlType, "TEXT"):
		return "string"
	case strings.Contains(mysqlType, "INT"):
		return "int"
	case strings.Contains(mysqlType, "BIGINT"):
		return "int64"
	case strings.Contains(mysqlType, "TIMESTAMP"):
		return "time.Time"
	case strings.Contains(mysqlType, "DATETIME"):
		return "time.Time"
	case strings.Contains(mysqlType, "BOOLEAN"):
		return "bool"
	case strings.Contains(mysqlType, "TINYINT(1)"):
		return "bool"
	case strings.Contains(mysqlType, "DECIMAL"):
		return "float64"
	case strings.Contains(mysqlType, "FLOAT"):
		return "float64"
	default:
		return "string"
	}
}

func mapPostgreSQLTypeToGo(pgType string) string {
	switch {
	case strings.Contains(pgType, "UUID"):
		return "uuid.UUID"
	case strings.Contains(pgType, "VARCHAR"):
		return "string"
	case strings.Contains(pgType, "TEXT"):
		return "string"
	case strings.Contains(pgType, "CHARACTER"):
		return "string"
	case strings.Contains(pgType, "INTEGER"):
		return "int"
	case strings.Contains(pgType, "BIGINT"):
		return "int64"
	case strings.Contains(pgType, "SMALLINT"):
		return "int16"
	case strings.Contains(pgType, "TIMESTAMP"):
		return "time.Time"
	case strings.Contains(pgType, "TIMESTAMPTZ"):
		return "time.Time"
	case strings.Contains(pgType, "DATE"):
		return "time.Time"
	case strings.Contains(pgType, "BOOLEAN"):
		return "bool"
	case strings.Contains(pgType, "NUMERIC"):
		return "float64"
	case strings.Contains(pgType, "DECIMAL"):
		return "float64"
	case strings.Contains(pgType, "REAL"):
		return "float32"
	case strings.Contains(pgType, "DOUBLE"):
		return "float64"
	case strings.Contains(pgType, "JSONB"):
		return "string"
	case strings.Contains(pgType, "JSON"):
		return "string"
	default:
		return "string"
	}
}

func buildGORMTags(col ColumnInfo) string {
	var tags []string

	if col.PrimaryKey {
		if col.GoType == "uuid.UUID" {
			tags = append(tags, `gorm:"type:char(36);primaryKey"`)
		} else {
			tags = append(tags, `gorm:"primaryKey"`)
		}
	}

	if !col.Nullable && !col.PrimaryKey {
		tags = append(tags, `gorm:"not null"`)
	}

	// Special handling for common column names
	switch col.Name {
	case "created_at":
		tags = append(tags, `gorm:"autoCreateTime"`)
	case "updated_at":
		tags = append(tags, `gorm:"autoUpdateTime"`)
	case "deleted_at":
		tags = append(tags, `gorm:"index"`)
	}

	return strings.Join(tags, " ")
}

func nullable(col gorm.ColumnType) bool {
	nullable, ok := col.Nullable()
	return ok && nullable
}

func primaryKey(col gorm.ColumnType) bool {
	pk, ok := col.PrimaryKey()
	return ok && pk
}

func detectRelationships(tableName string, columns []ColumnInfo, allTables []string) []RelationshipInfo {
	var relationships []RelationshipInfo
	singularizer := NewSingularizationRules()

	// 1. Detect many-to-one relationships (FK columns in current table)
	for _, col := range columns {
		if strings.HasSuffix(col.Name, "_id") && col.Name != "id" {
			// Extract potential table name from FK column
			// category_id → category
			fkBase := strings.TrimSuffix(col.Name, "_id")

			// Find matching table (try both singular and plural)
			referencedTable := findTableByName(fkBase, allTables, singularizer)
			if referencedTable != "" {
				relationships = append(relationships, RelationshipInfo{
					Type:             "many_to_one",
					Column:           col.Name,
					RelatedTable:     referencedTable,
					LocalKey:         col.Name,
					ReferencedColumn: "id",
				})
			}
		}
	}

	// 2. Detect one-to-many relationships (reverse lookup)
	tableNameSingular := singularizer.Singularize(tableName)
	expectedFKColumn := tableNameSingular + "_id"

	for _, otherTable := range allTables {
		if otherTable == tableName {
			continue
		}

		if hasColumnInTable(otherTable, expectedFKColumn) {
			relationships = append(relationships, RelationshipInfo{
				Type:         "one_to_many",
				RelatedTable: otherTable,
				ForeignKey:   expectedFKColumn,
				LocalKey:     "id",
			})
		}
	}

	return relationships
}

func findTableByName(name string, allTables []string, singularizer *SingularizationRules) string {
	name = strings.ToLower(name)

	// Try exact match first
	for _, table := range allTables {
		if strings.ToLower(table) == name {
			return table
		}
	}

	// Try pluralized version
	// category → look for "categories" table
	for _, table := range allTables {
		if singularizer.Singularize(strings.ToLower(table)) == name {
			return table
		}
	}

	return ""
}

func hasColumnInTable(tableName, columnName string) bool {
	db := database.GetDB()

	if !db.Migrator().HasTable(tableName) {
		return false
	}

	columnTypes, err := db.Migrator().ColumnTypes(tableName)
	if err != nil {
		return false
	}

	for _, col := range columnTypes {
		if strings.ToLower(col.Name()) == strings.ToLower(columnName) {
			return true
		}
	}

	return false
}
