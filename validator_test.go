package main

import (
	"testing"

	"google.golang.org/genai"
)

// probeDecl exercises every schema type the validator supports.
var probeDecl = &genai.FunctionDeclaration{
	Name: "probe",
	Parameters: &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"host":    {Type: genai.TypeString},
			"count":   {Type: genai.TypeInteger},
			"ratio":   {Type: genai.TypeNumber},
			"verbose": {Type: genai.TypeBoolean},
			"mode": {
				Type: genai.TypeString,
				Enum: []string{"fast", "full"},
			},
			"tags": {
				Type:  genai.TypeArray,
				Items: &genai.Schema{Type: genai.TypeString},
			},
			"opts": {
				Type: genai.TypeObject,
				Properties: map[string]*genai.Schema{
					"retries": {Type: genai.TypeInteger},
				},
				Required: []string{"retries"},
			},
			"meta": {
				Type: genai.TypeObject,
				Properties: map[string]*genai.Schema{
					"owner": {Type: genai.TypeString},
				},
			},
			"note": {
				Type:     genai.TypeString,
				Nullable: genai.Ptr(true),
			},
			"choice": {
				AnyOf: []*genai.Schema{{Type: genai.TypeString}},
			},
		},
		Required: []string{"host"},
	},
}

func TestValidateArgs(t *testing.T) {
	tests := []struct {
		name    string
		decl    *genai.FunctionDeclaration
		args    map[string]any
		wantErr bool
	}{
		{
			name: "valid empty arguments",
			decl: gpuStatusDecl,
			args: map[string]any{},
		},
		{
			name: "nil arguments",
			decl: gpuStatusDecl,
			args: nil,
		},
		{
			name:    "unexpected arguments",
			decl:    gpuStatusDecl,
			args:    map[string]any{"host": "other-host"},
			wantErr: true,
		},
		{
			name:    "nil declaration",
			decl:    nil,
			args:    nil,
			wantErr: true,
		},
		{
			name: "missing schema",
			decl: &genai.FunctionDeclaration{
				Name: "no_schema",
			},
			wantErr: true,
		},
		{
			name: "non-object schema",
			decl: &genai.FunctionDeclaration{
				Name: "invalid_schema",
				Parameters: &genai.Schema{
					Type: genai.TypeString,
				},
			},
			wantErr: true,
		},
		{
			name: "valid typed arguments",
			decl: probeDecl,
			args: map[string]any{
				"host":    "spark-e2fe",
				"count":   float64(3),
				"ratio":   0.5,
				"verbose": true,
				"mode":    "fast",
				"tags":    []any{"a", "b"},
				"opts":    map[string]any{"retries": float64(2)},
				"meta":    map[string]any{"owner": "avo"},
				"note":    nil,
			},
		},
		{
			name:    "missing required argument",
			decl:    probeDecl,
			args:    map[string]any{"count": float64(3)},
			wantErr: true,
		},
		{
			name:    "undeclared argument",
			decl:    probeDecl,
			args:    map[string]any{"host": "h", "port": float64(22)},
			wantErr: true,
		},
		{
			name:    "wrong type for string",
			decl:    probeDecl,
			args:    map[string]any{"host": float64(42)},
			wantErr: true,
		},
		{
			name:    "non-integral integer",
			decl:    probeDecl,
			args:    map[string]any{"host": "h", "count": 1.5},
			wantErr: true,
		},
		{
			name:    "wrong type for number",
			decl:    probeDecl,
			args:    map[string]any{"host": "h", "ratio": "0.5"},
			wantErr: true,
		},
		{
			name:    "wrong type for boolean",
			decl:    probeDecl,
			args:    map[string]any{"host": "h", "verbose": "true"},
			wantErr: true,
		},
		{
			name:    "value outside enum",
			decl:    probeDecl,
			args:    map[string]any{"host": "h", "mode": "slow"},
			wantErr: true,
		},
		{
			name:    "wrong type for array",
			decl:    probeDecl,
			args:    map[string]any{"host": "h", "tags": "a"},
			wantErr: true,
		},
		{
			name:    "wrong array item type",
			decl:    probeDecl,
			args:    map[string]any{"host": "h", "tags": []any{"a", float64(1)}},
			wantErr: true,
		},
		{
			name: "nested object missing required field",
			decl: probeDecl,
			args: map[string]any{
				"host": "h",
				"opts": map[string]any{},
			},
			wantErr: true,
		},
		{
			name: "nested object wrong type",
			decl: probeDecl,
			args: map[string]any{
				"host": "h",
				"opts": map[string]any{"retries": "2"},
			},
			wantErr: true,
		},
		{
			name:    "wrong type for object",
			decl:    probeDecl,
			args:    map[string]any{"host": "h", "meta": "x"},
			wantErr: true,
		},
		{
			name:    "null for non-nullable property",
			decl:    probeDecl,
			args:    map[string]any{"host": nil},
			wantErr: true,
		},
		{
			name:    "unsupported schema type",
			decl:    probeDecl,
			args:    map[string]any{"host": "h", "choice": "x"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateArgs(tt.decl, tt.args)

			if (err != nil) != tt.wantErr {
				t.Errorf(
					"ValidateArgs() error = %v, wantErr = %v",
					err, tt.wantErr,
				)
			}
		})
	}
}
