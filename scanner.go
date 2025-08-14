package goquery

import (
	"fmt"
	"reflect"
	"strings"
	"time"
)

// ScanIntoSlice scans database rows into a slice of structs
func ScanIntoSlice(rows Rows, dest any) error {
	destValue := reflect.ValueOf(dest)
	if destValue.Kind() != reflect.Ptr {
		return fmt.Errorf("dest must be a pointer to slice")
	}

	sliceValue := destValue.Elem()
	if sliceValue.Kind() != reflect.Slice {
		return fmt.Errorf("dest must be a pointer to slice")
	}

	// Get element type of the slice
	elemType := sliceValue.Type().Elem()

	// Handle pointer to struct
	isPtr := false
	if elemType.Kind() == reflect.Ptr {
		isPtr = true
		elemType = elemType.Elem()
	}

	if elemType.Kind() != reflect.Struct {
		return fmt.Errorf("slice element must be a struct or pointer to struct")
	}

	// Get column names from rows
	columns, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("failed to get columns: %w", err)
	}

	// Create field mapping
	fieldMap := createFieldMapping(elemType, columns)

	// Scan all rows
	for rows.Next() {
		// Create new instance
		elemValue := reflect.New(elemType).Elem()

		// Create scan destinations
		scanDests := make([]any, len(columns))
		for i, col := range columns {
			if fieldIndex, exists := fieldMap[col]; exists {
				field := elemValue.Field(fieldIndex)
				scanDests[i] = field.Addr().Interface()
			} else {
				// Use a dummy variable for unused columns
				var dummy any
				scanDests[i] = &dummy
			}
		}

		// Scan the row
		if err := rows.Scan(scanDests...); err != nil {
			return fmt.Errorf("failed to scan row: %w", err)
		}

		// Add to slice
		if isPtr {
			sliceValue.Set(reflect.Append(sliceValue, elemValue.Addr()))
		} else {
			sliceValue.Set(reflect.Append(sliceValue, elemValue))
		}
	}

	return rows.Err()
}

// createFieldMapping creates a mapping from column names to struct field indices
func createFieldMapping(structType reflect.Type, columns []string) map[string]int {
	fieldMap := make(map[string]int)

	for i := 0; i < structType.NumField(); i++ {
		field := structType.Field(i)

		// Skip unexported fields
		if !field.IsExported() {
			continue
		}

		// Get field name from tag or field name
		columnName := getColumnName(field)

		// Find matching column (case insensitive)
		for _, col := range columns {
			if strings.EqualFold(col, columnName) {
				fieldMap[col] = i
				break
			}
		}
	}

	return fieldMap
}

// getColumnName gets the column name from struct field tags or field name
func getColumnName(field reflect.StructField) string {
	// Check for db tag
	if tag := field.Tag.Get("db"); tag != "" {
		if tag == "-" {
			return ""
		}
		// Handle tag options like "column_name,omitempty"
		parts := strings.Split(tag, ",")
		return parts[0]
	}

	// Check for json tag as fallback
	if tag := field.Tag.Get("json"); tag != "" {
		if tag == "-" {
			return ""
		}
		parts := strings.Split(tag, ",")
		if parts[0] != "" {
			return parts[0]
		}
	}

	// Convert field name to snake_case
	return toSnakeCase(field.Name)
}

// toSnakeCase converts CamelCase to snake_case
func toSnakeCase(str string) string {
	var result strings.Builder
	for i, r := range str {
		if i > 0 && 'A' <= r && r <= 'Z' {
			result.WriteByte('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}

// StructToMap converts a struct to a map[string]any for database operations
func StructToMap(s any) (map[string]any, error) {
	value := reflect.ValueOf(s)
	if value.Kind() == reflect.Ptr {
		value = value.Elem()
	}

	if value.Kind() != reflect.Struct {
		return nil, fmt.Errorf("input must be a struct or pointer to struct")
	}

	result := make(map[string]any)
	structType := value.Type()

	for i := 0; i < value.NumField(); i++ {
		field := value.Field(i)
		fieldType := structType.Field(i)

		// Skip unexported fields
		if !fieldType.IsExported() {
			continue
		}

		columnName := getColumnName(fieldType)
		if columnName == "" {
			continue
		}

		// Handle nil pointers
		if field.Kind() == reflect.Ptr && field.IsNil() {
			result[columnName] = nil
			continue
		}

		// Handle non-nil pointers by dereferencing them
		if field.Kind() == reflect.Ptr {
			field = field.Elem()
		}

		// Get the actual value
		fieldValue := field.Interface()

		// Handle time.Time specially
		if t, ok := fieldValue.(time.Time); ok {
			if t.IsZero() {
				result[columnName] = nil
			} else {
				result[columnName] = t
			}
			continue
		}

		result[columnName] = fieldValue
	}

	return result, nil
}
