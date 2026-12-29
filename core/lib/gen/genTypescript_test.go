package gen

import "testing"

func TestIsImportable(t *testing.T) {
	tests := []struct {
		typeName string
		expected bool
	}{
		{"User", true},
		{"#CustomType", true},
		{"string", false},
		{"number", false},
		{"boolean", false},
		{"any", false},
	}

	for _, test := range tests {
		result := isImportable(test.typeName)
		if result != test.expected {
			t.Errorf("isImportable(%q) = %v; want %v", test.typeName, result, test.expected)
		}
	}
}

func TestIsConstant(t *testing.T) {
	tests := []struct {
		typeName string
		expected bool
	}{
		{"constants.UserStatus", true},
		{"constants.SomeOtherConstant", true},
		{"UserStatus", false},
		{"string", false},
		{"constants", false},
	}

	for _, test := range tests {
		result := isConstant(test.typeName)
		if result != test.expected {
			t.Errorf("isConstant(%q) = %v; want %v", test.typeName, result, test.expected)
		}
	}
}

func TestGetObjectNameAndImportPath(t *testing.T) {
	tests := []struct {
		baseType   string
		objName    string
		importPath string
	}{
		{"models.User", "User", "gen/models/User"},
		{"dtos.UserDTO", "UserDTO", "gen/dtos/UserDTO"},
		{"CustomType", "CustomType", "./CustomType"},
	}

	for _, test := range tests {
		objName, importPath := getObjectNameAndImportPath(test.baseType)
		if objName != test.objName || importPath != test.importPath {
			t.Errorf("getObjectNameAndImportPath(%q) = (%q, %q); want (%q, %q)", test.baseType, objName, importPath, test.objName, test.importPath)
		}
	}
}

func TestRequireConstructor(t *testing.T) {
	tests := []struct {
		typeName string
		expected bool
	}{
		{"User", true},
		{"[]User", false},
		{"map[string]User", true},
		{"[]*User", false},
	}

	for _, test := range tests {
		result := requireConstructor(test.typeName)
		if result != test.expected {
			t.Errorf("requireConstructor(%q) = %v; want %v", test.typeName, result, test.expected)
		}
	}
}

func TestGenImportNames(t *testing.T) {
	columns := map[string]string{
		"User":       "models.User",
		"UserDTO":    "dtos.UserDTO",
		"CustomType": "CustomType",
	}

	wantImportNames := []string{"CustomType", "dtos.UserDTO", "models.User"}

	importNames, imported := genImportNames(columns)

	if len(importNames) != len(wantImportNames) {
		t.Errorf("Expected %d import names, got %d", len(wantImportNames), len(importNames))
	}

	for i, name := range importNames {
		// Ensure alphabetical order of import names
		if name != wantImportNames[i] {
			t.Errorf("Expected import name %q at index %d, got %q", wantImportNames[i], i, name)
		}
		if _, ok := imported[name]; !ok {
			t.Errorf("Expected imported map to contain %q", name)
		}
	}
}
