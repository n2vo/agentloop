package main

import (
	"fmt"
	"math"
	"slices"

	"google.golang.org/genai"
)

// ValidateArgs checks tool arguments against the declared input schema.
// It rejects undeclared arguments, missing required arguments, null values
// for non-nullable properties, and values whose type does not match the
// declared type, including enum values, array items, and nested objects.
// Not checked: AnyOf, Format, Pattern, and the Min/Max bounds.
func ValidateArgs(
	decl *genai.FunctionDeclaration,
	args map[string]any,
) error {
	if decl == nil {
		return fmt.Errorf("nil tool declaration")
	}

	if decl.Parameters == nil {
		return fmt.Errorf("tool %q has no input schema", decl.Name)
	}

	if decl.Parameters.Type != genai.TypeObject {
		return fmt.Errorf("tool %q requires an object schema", decl.Name)
	}

	if err := validateObject(decl.Parameters, args, "args"); err != nil {
		return fmt.Errorf("tool %q: %w", decl.Name, err)
	}

	return nil
}

// validateObject checks an object's fields against its schema.
func validateObject(
	schema *genai.Schema,
	obj map[string]any,
	path string,
) error {
	for _, name := range schema.Required {
		if _, ok := obj[name]; !ok {
			return fmt.Errorf("%s.%s: missing required argument", path, name)
		}
	}

	for name, value := range obj {
		prop, ok := schema.Properties[name]
		if !ok {
			return fmt.Errorf("%s.%s: undeclared argument", path, name)
		}

		if err := validateValue(prop, value, path+"."+name); err != nil {
			return err
		}
	}

	return nil
}

// validateValue checks one value against its schema. Values are expected
// in the form encoding/json produces: string, float64, bool, []any,
// map[string]any, or nil.
func validateValue(schema *genai.Schema, value any, path string) error {
	if schema == nil {
		return fmt.Errorf("%s: nil schema", path)
	}

	if value == nil {
		if schema.Nullable != nil && *schema.Nullable {
			return nil
		}
		return fmt.Errorf("%s: null is not allowed", path)
	}

	switch schema.Type {
	case genai.TypeString:
		s, ok := value.(string)
		if !ok {
			return fmt.Errorf("%s: want string, got %T", path, value)
		}
		if len(schema.Enum) > 0 && !slices.Contains(schema.Enum, s) {
			return fmt.Errorf("%s: %q is not one of %v", path, s, schema.Enum)
		}

	case genai.TypeNumber:
		if _, ok := value.(float64); !ok {
			return fmt.Errorf("%s: want number, got %T", path, value)
		}

	case genai.TypeInteger:
		f, ok := value.(float64)
		if !ok || f != math.Trunc(f) {
			return fmt.Errorf("%s: want integer, got %v", path, value)
		}

	case genai.TypeBoolean:
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("%s: want boolean, got %T", path, value)
		}

	case genai.TypeArray:
		items, ok := value.([]any)
		if !ok {
			return fmt.Errorf("%s: want array, got %T", path, value)
		}
		if schema.Items == nil {
			return nil
		}
		for i, item := range items {
			itemPath := fmt.Sprintf("%s[%d]", path, i)
			if err := validateValue(schema.Items, item, itemPath); err != nil {
				return err
			}
		}

	case genai.TypeObject:
		obj, ok := value.(map[string]any)
		if !ok {
			return fmt.Errorf("%s: want object, got %T", path, value)
		}
		return validateObject(schema, obj, path)

	default:
		return fmt.Errorf("%s: unsupported schema type %q", path, schema.Type)
	}

	return nil
}
