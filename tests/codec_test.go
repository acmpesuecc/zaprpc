package zaprpc_test

import (
	"bytes"
	"reflect"
	"testing"

	zaprpc "github.com/achyuthcodes30/zaprpc"
)

func TestCBORCodecName(t *testing.T) {
	codec := &zaprpc.CBORCodec{}
	if codec.Name() != "cbor" {
		t.Errorf("Expected codec name 'cbor', got '%s'", codec.Name())
	}
}

func TestCBORCodecBasicTypes(t *testing.T) {
	codec := &zaprpc.CBORCodec{}

	tests := []struct {
		name string
		data interface{}
	}{
		{"Integer", 42},
		{"Negative Integer", -100},
		{"Zero", 0},
		{"String", "hello world"},
		{"Empty String", ""},
		{"Boolean True", true},
		{"Boolean False", false},
		{"Float64", 3.14159},
		{"Negative Float", -2.71828},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := codec.Marshal(&buf, tt.data); err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			var decoded interface{}
			if err := codec.Unmarshal(&buf, &decoded); err != nil {
				t.Fatalf("Unmarshal failed: %v", err)
			}

			// Type conversion for numeric types
			switch v := tt.data.(type) {
			case int:
				if d, ok := decoded.(uint64); ok && v >= 0 {
					decoded = int(d)
				} else if d, ok := decoded.(int64); ok {
					decoded = int(d)
				}
			case float64:
				if _, ok := decoded.(float64); !ok {
					t.Errorf("Expected float64, got %T", decoded)
				}
			}

			if !reflect.DeepEqual(tt.data, decoded) {
				t.Errorf("Data mismatch. Got: %v (%T), Want: %v (%T)", decoded, decoded, tt.data, tt.data)
			}
		})
	}
}

func TestCBORCodecArrays(t *testing.T) {
	codec := &zaprpc.CBORCodec{}

	tests := []struct {
		name string
		data interface{}
	}{
		{"Empty Array", []interface{}{}},
		{"Integer Array", []int{1, 2, 3, 4, 5}},
		{"String Array", []string{"foo", "bar", "baz"}},
		{"Mixed Array", []interface{}{1, "two", 3.0, true}},
		{"Nested Array", []interface{}{[]int{1, 2}, []int{3, 4}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := codec.Marshal(&buf, tt.data); err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			var decoded interface{}
			if err := codec.Unmarshal(&buf, &decoded); err != nil {
				t.Fatalf("Unmarshal failed: %v", err)
			}
		})
	}
}

func TestCBORCodecMaps(t *testing.T) {
	codec := &zaprpc.CBORCodec{}

	tests := []struct {
		name string
		data map[string]interface{}
	}{
		{
			name: "Simple Map",
			data: map[string]interface{}{
				"foo": "bar",
				"baz": 123,
			},
		},
		{
			name: "Empty Map",
			data: map[string]interface{}{},
		},
		{
			name: "Nested Map",
			data: map[string]interface{}{
				"level1": map[string]interface{}{
					"level2": map[string]interface{}{
						"level3": "deep value",
					},
				},
			},
		},
		{
			name: "Complex Map",
			data: map[string]interface{}{
				"string":  "value",
				"integer": 42,
				"float":   3.14,
				"bool":    true,
				"array":   []int{1, 2, 3},
				"nested": map[string]interface{}{
					"key": "value",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := codec.Marshal(&buf, tt.data); err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			var decoded map[string]interface{}
			if err := codec.Unmarshal(&buf, &decoded); err != nil {
				t.Fatalf("Unmarshal failed: %v", err)
			}
		})
	}
}

func TestCBORCodecStructs(t *testing.T) {
	codec := &zaprpc.CBORCodec{}

	type Person struct {
		Name   string
		Age    int
		Email  string
		Active bool
	}

	type Address struct {
		Street  string
		City    string
		ZipCode int
	}

	type Employee struct {
		Person  Person
		Address Address
		Salary  float64
	}

	tests := []struct {
		name string
		data interface{}
	}{
		{
			name: "Simple Struct",
			data: Person{
				Name:   "John Doe",
				Age:    30,
				Email:  "john@example.com",
				Active: true,
			},
		},
		{
			name: "Nested Struct",
			data: Employee{
				Person: Person{
					Name:   "Jane Smith",
					Age:    28,
					Email:  "jane@example.com",
					Active: true,
				},
				Address: Address{
					Street:  "123 Main St",
					City:    "New York",
					ZipCode: 10001,
				},
				Salary: 75000.50,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := codec.Marshal(&buf, tt.data); err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			// Decode into the same type
			decoded := reflect.New(reflect.TypeOf(tt.data)).Interface()
			if err := codec.Unmarshal(&buf, decoded); err != nil {
				t.Fatalf("Unmarshal failed: %v", err)
			}

			decodedValue := reflect.ValueOf(decoded).Elem().Interface()
			if !reflect.DeepEqual(tt.data, decodedValue) {
				t.Errorf("Data mismatch. Got: %+v, Want: %+v", decodedValue, tt.data)
			}
		})
	}
}

func TestCBORCodecLargeData(t *testing.T) {
	codec := &zaprpc.CBORCodec{}

	// Create a large array
	largeArray := make([]int, 10000)
	for i := range largeArray {
		largeArray[i] = i
	}

	var buf bytes.Buffer
	if err := codec.Marshal(&buf, largeArray); err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var decoded []int
	if err := codec.Unmarshal(&buf, &decoded); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if len(decoded) != len(largeArray) {
		t.Errorf("Array length mismatch. Got: %d, Want: %d", len(decoded), len(largeArray))
	}
}

func TestCBORCodecEdgeCases(t *testing.T) {
	codec := &zaprpc.CBORCodec{}

	tests := []struct {
		name string
		data interface{}
	}{
		{"Max Int64", int64(9223372036854775807)},
		{"Min Int64", int64(-9223372036854775808)},
		{"Very Small Float", 1e-10},
		{"Very Large Float", 1e10},
		{"Unicode String", "Hello 世界 🌍"},
		{"Special Characters", "!@#$%^&*()_+-=[]{}|;:',.<>?/~`"},
		{"Null Slice", []int(nil)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := codec.Marshal(&buf, tt.data); err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			decoded := reflect.New(reflect.TypeOf(tt.data)).Interface()
			if err := codec.Unmarshal(&buf, decoded); err != nil {
				t.Fatalf("Unmarshal failed: %v", err)
			}
		})
	}
}

func TestCBORCodecRoundTrip(t *testing.T) {
	codec := &zaprpc.CBORCodec{}

	originalData := map[string]interface{}{
		"name":   "Alice",
		"age":    25,
		"scores": []int{95, 87, 92},
		"metadata": map[string]interface{}{
			"timestamp": 1634567890,
			"verified":  true,
		},
	}

	// First encoding
	var buf1 bytes.Buffer
	if err := codec.Marshal(&buf1, originalData); err != nil {
		t.Fatalf("First marshal failed: %v", err)
	}

	// First decoding
	var decoded1 map[string]interface{}
	if err := codec.Unmarshal(&buf1, &decoded1); err != nil {
		t.Fatalf("First unmarshal failed: %v", err)
	}

	// Second encoding (round-trip)
	var buf2 bytes.Buffer
	if err := codec.Marshal(&buf2, decoded1); err != nil {
		t.Fatalf("Second marshal failed: %v", err)
	}

	// Second decoding
	var decoded2 map[string]interface{}
	if err := codec.Unmarshal(&buf2, &decoded2); err != nil {
		t.Fatalf("Second unmarshal failed: %v", err)
	}

	// Compare the two buffer contents
	if !bytes.Equal(buf1.Bytes(), buf2.Bytes()) {
		t.Error("Round-trip encoding produced different results")
	}
}

func TestCBORCodecInvalidData(t *testing.T) {
	codec := &zaprpc.CBORCodec{}

	// Try to unmarshal invalid CBOR data
	invalidData := []byte{0xFF, 0xFF, 0xFF, 0xFF}
	var decoded interface{}

	buf := bytes.NewBuffer(invalidData)
	err := codec.Unmarshal(buf, &decoded)

	if err == nil {
		t.Error("Expected error when unmarshaling invalid data, got nil")
	}
}

func TestCBORCodecEmptyBuffer(t *testing.T) {
	codec := &zaprpc.CBORCodec{}

	var buf bytes.Buffer
	var decoded interface{}

	err := codec.Unmarshal(&buf, &decoded)

	if err == nil {
		t.Error("Expected error when unmarshaling from empty buffer, got nil")
	}
}
