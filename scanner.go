package goquery

import (
	"fmt"
	"reflect"
	"strings"
	"time"
)

func ScanIntoSlice(rows Rows, dest any) error {
	destValue := reflect.ValueOf(dest)
	if destValue.Kind() != reflect.Ptr {
		return fmt.Errorf("dest must be a pointer to slice")
	}

	sliceValue := destValue.Elem()
	if sliceValue.Kind() != reflect.Slice {
		return fmt.Errorf("dest must be a pointer to slice")
	}

	elemType := sliceValue.Type().Elem()

	isPtr := false
	if elemType.Kind() == reflect.Ptr {
		isPtr = true
		elemType = elemType.Elem()
	}

	if elemType.Kind() != reflect.Struct {
		return fmt.Errorf("slice element must be a struct or pointer to struct")
	}

	columns, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("failed to get columns: %w", err)
	}

	fieldMap := createFieldMapping(elemType, columns)

	for rows.Next() {
		elemValue := reflect.New(elemType).Elem()

		scanDests := make([]any, len(columns))
		for i, col := range columns {
			if fieldIndex, exists := fieldMap[col]; exists {
				field := elemValue.Field(fieldIndex)
				scanDests[i] = field.Addr().Interface()
			} else {
				var dummy any
				scanDests[i] = &dummy
			}
		}

		if err := rows.Scan(scanDests...); err != nil {
			return fmt.Errorf("failed to scan row: %w", err)
		}

		if isPtr {
			sliceValue.Set(reflect.Append(sliceValue, elemValue.Addr()))
		} else {
			sliceValue.Set(reflect.Append(sliceValue, elemValue))
		}
	}

	return rows.Err()
}

func createFieldMapping(structType reflect.Type, columns []string) map[string]int {
	fieldMap := make(map[string]int)

	for i := 0; i < structType.NumField(); i++ {
		field := structType.Field(i)

		if !field.IsExported() {
			continue
		}

		columnName := getColumnName(field)

		for _, col := range columns {
			if strings.EqualFold(col, columnName) {
				fieldMap[col] = i
				break
			}
		}
	}

	return fieldMap
}

func getColumnName(field reflect.StructField) string {
	if tag := field.Tag.Get("db"); tag != "" {
		if tag == "-" {
			return ""
		}
		parts := strings.Split(tag, ",")
		return parts[0]
	}

	if tag := field.Tag.Get("json"); tag != "" {
		if tag == "-" {
			return ""
		}
		parts := strings.Split(tag, ",")
		if parts[0] != "" {
			return parts[0]
		}
	}

	return toSnakeCase(field.Name)
}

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

		if !fieldType.IsExported() {
			continue
		}

		columnName := getColumnName(fieldType)
		if columnName == "" {
			continue
		}

		if field.Kind() == reflect.Ptr && field.IsNil() {
			result[columnName] = nil
			continue
		}

		if field.Kind() == reflect.Ptr {
			field = field.Elem()
		}

		fieldValue := field.Interface()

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
