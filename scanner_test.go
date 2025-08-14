package goquery

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// ScannerMockRows implementa a interface Rows para testes do scanner
type ScannerMockRows struct {
	columns      []string
	data         [][]any
	currentRow   int
	closed       bool
	scanError    error
	nextError    error
	closeError   error
	columnsError error
}

func NewScannerMockRows(columns []string, data [][]any) *ScannerMockRows {
	return &ScannerMockRows{
		columns:    columns,
		data:       data,
		currentRow: -1,
	}
}

func (m *ScannerMockRows) Next() bool {
	if m.nextError != nil {
		return false
	}
	m.currentRow++
	return m.currentRow < len(m.data)
}

func (m *ScannerMockRows) Scan(dest ...any) error {
	if m.scanError != nil {
		return m.scanError
	}
	if m.currentRow >= len(m.data) {
		return errors.New("no more rows")
	}

	row := m.data[m.currentRow]
	for i, val := range row {
		if i < len(dest) {
			destValue := reflect.ValueOf(dest[i])
			if destValue.Kind() == reflect.Ptr {
				destValue.Elem().Set(reflect.ValueOf(val))
			}
		}
	}
	return nil
}

func (m *ScannerMockRows) Close() error {
	m.closed = true
	return m.closeError
}

func (m *ScannerMockRows) Columns() ([]string, error) {
	if m.columnsError != nil {
		return nil, m.columnsError
	}
	return m.columns, nil
}

func (m *ScannerMockRows) Err() error {
	return nil
}

// Structs de teste
type TestUser struct {
	ID       int    `db:"id"`
	Name     string `db:"name"`
	Email    string `db:"email"`
	Age      int    `db:"age"`
	IsActive bool   `db:"is_active"`
}

type TestUserPtr struct {
	ID       *int    `db:"id"`
	Name     *string `db:"name"`
	Email    *string `db:"email"`
	Age      *int    `db:"age"`
	IsActive *bool   `db:"is_active"`
}

type TestUserWithTime struct {
	ID        int        `db:"id"`
	Name      string     `db:"name"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt *time.Time `db:"updated_at"`
}

type TestUserWithTags struct {
	ID       int    `db:"user_id"`
	Name     string `json:"user_name"`
	Email    string `db:"-"`
	Age      int    `db:"age,omitempty"`
	IsActive bool   `db:"is_active"`
}

type TestUserUnexported struct {
	ID       int    `db:"id"`
	Name     string `db:"name"`
	password string `db:"password"` // campo não exportado
}

func TestScanIntoSlice(t *testing.T) {
	tests := []struct {
		name        string
		columns     []string
		data        [][]any
		dest        any
		expectError bool
		expectedLen int
	}{
		{
			name:    "scan into slice of structs",
			columns: []string{"id", "name", "email", "age", "is_active"},
			data: [][]any{
				{1, "João", "joao@example.com", 25, true},
				{2, "Maria", "maria@example.com", 30, false},
			},
			dest:        &[]TestUser{},
			expectError: false,
			expectedLen: 2,
		},
		{
			name:    "scan into slice of pointer structs",
			columns: []string{"id", "name", "email", "age", "is_active"},
			data: [][]any{
				{1, "João", "joao@example.com", 25, true},
			},
			dest:        &[]*TestUser{},
			expectError: false,
			expectedLen: 1,
		},
		{
			name:    "scan with different column case",
			columns: []string{"ID", "NAME", "EMAIL", "AGE", "IS_ACTIVE"},
			data: [][]any{
				{1, "João", "joao@example.com", 25, true},
			},
			dest:        &[]TestUser{},
			expectError: false,
			expectedLen: 1,
		},
		{
			name:    "scan with extra columns",
			columns: []string{"id", "name", "email", "age", "is_active", "extra_column"},
			data: [][]any{
				{1, "João", "joao@example.com", 25, true, "extra_value"},
			},
			dest:        &[]TestUser{},
			expectError: false,
			expectedLen: 1,
		},
		{
			name:        "dest not a pointer",
			columns:     []string{"id", "name"},
			data:        [][]any{{1, "João"}},
			dest:        []TestUser{},
			expectError: true,
		},
		{
			name:        "dest not a slice",
			columns:     []string{"id", "name"},
			data:        [][]any{{1, "João"}},
			dest:        &TestUser{},
			expectError: true,
		},
		{
			name:        "slice element not a struct",
			columns:     []string{"id", "name"},
			data:        [][]any{{1, "João"}},
			dest:        &[]int{},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRows := NewScannerMockRows(tt.columns, tt.data)
			err := ScanIntoSlice(mockRows, tt.dest)

			if tt.expectError {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)

			destValue := reflect.ValueOf(tt.dest).Elem()
			assert.Equal(t, tt.expectedLen, destValue.Len())
		})
	}
}

func TestScanIntoSliceWithErrors(t *testing.T) {
	t.Run("columns error", func(t *testing.T) {
		mockRows := &ScannerMockRows{
			columnsError: errors.New("columns error"),
		}
		dest := &[]TestUser{}
		err := ScanIntoSlice(mockRows, dest)
		assert.Error(t, err)
	})

	t.Run("scan error", func(t *testing.T) {
		mockRows := NewScannerMockRows([]string{"id", "name"}, [][]any{{1, "João"}})
		mockRows.scanError = errors.New("scan error")
		dest := &[]TestUser{}
		err := ScanIntoSlice(mockRows, dest)
		assert.Error(t, err)
	})
}

func TestCreateFieldMapping(t *testing.T) {
	tests := []struct {
		name     string
		columns  []string
		expected map[string]int
	}{
		{
			name:    "basic mapping",
			columns: []string{"id", "name", "email"},
			expected: map[string]int{
				"id":    0,
				"name":  1,
				"email": 2,
			},
		},
		{
			name:    "case insensitive mapping",
			columns: []string{"ID", "NAME", "EMAIL"},
			expected: map[string]int{
				"ID":    0,
				"NAME":  1,
				"EMAIL": 2,
			},
		},
		{
			name:    "with db tags",
			columns: []string{"user_id", "user_name", "age"},
			expected: map[string]int{
				"user_id":   0,
				"user_name": 1,
				"age":       3,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var user any
			if tt.name == "with db tags" {
				user = TestUserWithTags{}
			} else {
				user = TestUser{}
			}
			structType := reflect.TypeOf(user)
			result := createFieldMapping(structType, tt.columns)

			for col, expectedIndex := range tt.expected {
				actualIndex, exists := result[col]
				assert.True(t, exists, "expected column %s to be mapped", col)
				assert.Equal(t, expectedIndex, actualIndex, "expected column %s to map to index %d, got %d", col, expectedIndex, actualIndex)
			}
		})
	}
}

func TestGetColumnName(t *testing.T) {
	tests := []struct {
		name     string
		field    reflect.StructField
		expected string
	}{
		{
			name: "db tag",
			field: reflect.StructField{
				Name: "Name",
				Tag:  `db:"user_name"`,
			},
			expected: "user_name",
		},
		{
			name: "db tag with options",
			field: reflect.StructField{
				Name: "Age",
				Tag:  `db:"age,omitempty"`,
			},
			expected: "age",
		},
		{
			name: "db tag ignore",
			field: reflect.StructField{
				Name: "Password",
				Tag:  `db:"-"`,
			},
			expected: "",
		},
		{
			name: "json tag fallback",
			field: reflect.StructField{
				Name: "Name",
				Tag:  `json:"user_name"`,
			},
			expected: "user_name",
		},
		{
			name: "no tag - snake case conversion",
			field: reflect.StructField{
				Name: "UserName",
				Tag:  "",
			},
			expected: "user_name",
		},
		{
			name: "no tag - simple name",
			field: reflect.StructField{
				Name: "name",
				Tag:  "",
			},
			expected: "name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getColumnName(tt.field)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestToSnakeCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"UserName", "user_name"},
		{"userName", "user_name"},
		{"User", "user"},
		{"user", "user"},
		{"UserID", "user_i_d"},
		{"ID", "i_d"},
		{"HTTPRequest", "h_t_t_p_request"},
		{"JSONData", "j_s_o_n_data"},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := toSnakeCase(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestStructToMap(t *testing.T) {
	now := time.Now()
	zeroTime := time.Time{}

	tests := []struct {
		name        string
		input       any
		expectError bool
		expected    map[string]any
	}{
		{
			name: "basic struct",
			input: TestUser{
				ID:       1,
				Name:     "João",
				Email:    "joao@example.com",
				Age:      25,
				IsActive: true,
			},
			expectError: false,
			expected: map[string]any{
				"id":        1,
				"name":      "João",
				"email":     "joao@example.com",
				"age":       25,
				"is_active": true,
			},
		},
		{
			name: "pointer to struct",
			input: &TestUser{
				ID:       1,
				Name:     "João",
				Email:    "joao@example.com",
				Age:      25,
				IsActive: true,
			},
			expectError: false,
			expected: map[string]any{
				"id":        1,
				"name":      "João",
				"email":     "joao@example.com",
				"age":       25,
				"is_active": true,
			},
		},
		{
			name: "struct with time fields",
			input: TestUserWithTime{
				ID:        1,
				Name:      "João",
				CreatedAt: now,
				UpdatedAt: &now,
			},
			expectError: false,
			expected: map[string]any{
				"id":         1,
				"name":       "João",
				"created_at": now,
				"updated_at": now,
			},
		},
		{
			name: "struct with zero time",
			input: TestUserWithTime{
				ID:        1,
				Name:      "João",
				CreatedAt: zeroTime,
				UpdatedAt: nil,
			},
			expectError: false,
			expected: map[string]any{
				"id":         1,
				"name":       "João",
				"created_at": nil,
				"updated_at": nil,
			},
		},
		{
			name: "struct with tags",
			input: TestUserWithTags{
				ID:       1,
				Name:     "João",
				Email:    "joao@example.com",
				Age:      25,
				IsActive: true,
			},
			expectError: false,
			expected: map[string]any{
				"user_id":   1,
				"user_name": "João",
				"age":       25,
				"is_active": true,
			},
		},
		{
			name:        "not a struct",
			input:       "not a struct",
			expectError: true,
		},
		{
			name:        "nil input",
			input:       nil,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := StructToMap(tt.input)

			if tt.expectError {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, len(tt.expected), len(result))

			for key, expectedValue := range tt.expected {
				actualValue, exists := result[key]
				assert.True(t, exists, "expected key %s to exist", key)
				assert.Equal(t, expectedValue, actualValue, "expected %v for key %s, got %v", expectedValue, key, actualValue)
			}
		})
	}
}

func TestStructToMapWithNilPointers(t *testing.T) {
	name := "João"
	age := 25
	active := true

	tests := []struct {
		name     string
		input    TestUserPtr
		expected map[string]any
	}{
		{
			name: "all nil pointers",
			input: TestUserPtr{
				ID:       nil,
				Name:     nil,
				Email:    nil,
				Age:      nil,
				IsActive: nil,
			},
			expected: map[string]any{
				"id":        nil,
				"name":      nil,
				"email":     nil,
				"age":       nil,
				"is_active": nil,
			},
		},
		{
			name: "mixed nil and non-nil pointers",
			input: TestUserPtr{
				ID:       &age,
				Name:     &name,
				Email:    nil,
				Age:      &age,
				IsActive: &active,
			},
			expected: map[string]any{
				"id":        age,
				"name":      name,
				"email":     nil,
				"age":       age,
				"is_active": active,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := StructToMap(tt.input)
			assert.NoError(t, err)
			assert.Equal(t, len(tt.expected), len(result))

			for key, expectedValue := range tt.expected {
				actualValue, exists := result[key]
				assert.True(t, exists, "expected key %s to exist", key)
				assert.Equal(t, expectedValue, actualValue, "expected %v for key %s, got %v", expectedValue, key, actualValue)
			}
		})
	}
}

func TestStructToMapWithTimePointers(t *testing.T) {
	now := time.Now()
	zeroTime := time.Time{}

	tests := []struct {
		name  string
		input struct {
			Time1 *time.Time `db:"time1"`
			Time2 *time.Time `db:"time2"`
			Time3 *time.Time `db:"time3"`
		}
		expected map[string]any
	}{
		{
			name: "nil time pointer",
			input: struct {
				Time1 *time.Time `db:"time1"`
				Time2 *time.Time `db:"time2"`
				Time3 *time.Time `db:"time3"`
			}{
				Time1: nil,
				Time2: &now,
				Time3: &zeroTime,
			},
			expected: map[string]any{
				"time1": nil,
				"time2": now,
				"time3": nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := StructToMap(tt.input)
			assert.NoError(t, err)
			assert.Equal(t, len(tt.expected), len(result))

			for key, expectedValue := range tt.expected {
				actualValue, exists := result[key]
				assert.True(t, exists, "expected key %s to exist", key)
				assert.Equal(t, expectedValue, actualValue, "expected %v for key %s, got %v", expectedValue, key, actualValue)
			}
		})
	}
}
