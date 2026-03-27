// Copyright IBM Corp. 2025
// SPDX-License-Identifier: MPL-2.0

package tools

import (
	"strings"
	"testing"
)

// shared test JSON helpers

var testModuleJSON = []byte(`{
	"id": "namespace/name/provider/1.0.0",
	"owner": "owner",
	"namespace": "namespace",
	"name": "name",
	"version": "1.0.0",
	"provider": "provider",
	"provider_logo_url": "",
	"description": "A test module",
	"source": "source",
	"tag": "",
	"published_at": "2023-01-01T00:00:00Z",
	"downloads": 1,
	"verified": true,
	"root": {
		"path": "",
		"name": "root",
		"readme": "",
		"empty": false,
		"inputs": [
			{"name": "input1", "type": "string", "description": "desc", "default": "val", "required": true}
		],
		"outputs": [
			{"name": "output1", "description": "desc"}
		],
		"dependencies": [],
		"provider_dependencies": [
			{"name": "prov1", "namespace": "ns", "source": "src", "version": "1.0.0"}
		],
		"resources": []
	},
	"submodules": [
		{
			"path": "modules/consul-cluster",
			"name": "consul-cluster",
			"readme": "",
			"empty": false,
			"inputs": [
				{"name": "cluster_name", "type": "string", "description": "cluster name", "default": "", "required": true},
				{"name": "ami_id", "type": "string", "description": "AMI ID", "default": "", "required": true}
			],
			"outputs": [
				{"name": "asg_name", "description": ""},
				{"name": "cluster_size", "description": ""}
			],
			"dependencies": [],
			"provider_dependencies": [],
			"resources": [
				{"name": "autoscaling_group", "type": "aws_autoscaling_group"},
				{"name": "launch_configuration", "type": "aws_launch_configuration"}
			]
		}
	],
	"examples": [
		{"path": "", "name": "example1", "readme": "example readme", "empty": false, "inputs": [], "outputs": [], "dependencies": [], "provider_dependencies": [], "resources": []}
	],
	"providers": ["provider"],
	"versions": ["1.0.0"],
	"deprecation": null
}`)

// --- UnmarshalModuleSingular ---
func TestUnmarshalModuleSingular_ValidAllFields(t *testing.T) {
	out, err := unmarshalTerraformModule(testModuleJSON)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(out, "A test module") {
		t.Errorf("expected output to contain module description, got %q", out)
	}
	if !strings.Contains(out, "input1") {
		t.Errorf("expected output to contain input variable, got %q", out)
	}
	if !strings.Contains(out, "example1") {
		t.Errorf("expected output to contain example name, got %q", out)
	}
	// Should include submodule list
	if !strings.Contains(out, "Available Submodules") {
		t.Errorf("expected output to contain 'Available Submodules' section, got %q", out)
	}
	if !strings.Contains(out, "modules/consul-cluster") {
		t.Errorf("expected output to contain submodule path, got %q", out)
	}
}

func TestUnmarshalModuleSingular_EmptySections(t *testing.T) {
	resp := []byte(`{
		"id": "namespace/name/provider/1.0.0",
		"owner": "owner",
		"namespace": "namespace",
		"name": "name",
		"version": "1.0.0",
		"provider": "provider",
		"provider_logo_url": "",
		"description": "A test module",
		"source": "source",
		"tag": "",
		"published_at": "2023-01-01T00:00:00Z",
		"downloads": 1,
		"verified": true,
		"root": {
			"path": "",
			"name": "root",
			"readme": "",
			"empty": false,
			"inputs": [],
			"outputs": [],
			"dependencies": [],
			"provider_dependencies": [],
			"resources": []
		},
		"submodules": [],
		"examples": [],
		"providers": ["provider"],
		"versions": ["1.0.0"],
		"deprecation": null
	}`)
	out, err := unmarshalTerraformModule(resp)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(out, "A test module") {
		t.Errorf("expected output to contain description, got %q", out)
	}
	// No submodules → no submodule section
	if strings.Contains(out, "Available Submodules") {
		t.Errorf("expected no 'Available Submodules' section when submodules is empty, got %q", out)
	}
}

func TestUnmarshalModuleSingular_InvalidJSON(t *testing.T) {
	resp := []byte(`not a json`)
	_, err := unmarshalTerraformModule(resp)
	if err == nil || !strings.Contains(err.Error(), "unmarshalling module details") {
		t.Errorf("expected unmarshalling error, got %v", err)
	}
}

// --- UnmarshalAllSubmodules ---
func TestUnmarshalAllSubmodules_WithSubmodules(t *testing.T) {
	out, err := unmarshalAllSubmodules(testModuleJSON)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(out, "modules/consul-cluster") {
		t.Errorf("expected output to contain submodule path, got %q", out)
	}
	if !strings.Contains(out, "cluster_name") {
		t.Errorf("expected output to contain submodule input 'cluster_name', got %q", out)
	}
	if !strings.Contains(out, "asg_name") {
		t.Errorf("expected output to contain submodule output 'asg_name', got %q", out)
	}
	if !strings.Contains(out, "aws_autoscaling_group") {
		t.Errorf("expected output to contain resource type, got %q", out)
	}
}

func TestUnmarshalAllSubmodules_NoSubmodules(t *testing.T) {
	resp := []byte(`{
		"namespace": "ns", "name": "mod", "provider": "aws", "version": "1.0.0",
		"submodules": []
	}`)
	out, err := unmarshalAllSubmodules(resp)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(out, "No submodules found") {
		t.Errorf("expected 'No submodules found' message, got %q", out)
	}
}

func TestUnmarshalAllSubmodules_InvalidJSON(t *testing.T) {
	_, err := unmarshalAllSubmodules([]byte(`not json`))
	if err == nil || !strings.Contains(err.Error(), "unmarshalling module details") {
		t.Errorf("expected unmarshalling error, got %v", err)
	}
}

// --- UnmarshalSubmodule ---
func TestUnmarshalSubmodule_FoundByName(t *testing.T) {
	out, err := unmarshalSubmodule(testModuleJSON, "consul-cluster")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(out, "modules/consul-cluster") {
		t.Errorf("expected output to contain submodule path, got %q", out)
	}
	if !strings.Contains(out, "cluster_name") {
		t.Errorf("expected output to contain submodule input, got %q", out)
	}
}

func TestUnmarshalSubmodule_FoundByPath(t *testing.T) {
	out, err := unmarshalSubmodule(testModuleJSON, "modules/consul-cluster")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(out, "modules/consul-cluster") {
		t.Errorf("expected output to contain submodule path, got %q", out)
	}
}

func TestUnmarshalSubmodule_NotFound(t *testing.T) {
	_, err := unmarshalSubmodule(testModuleJSON, "nonexistent-module")
	if err == nil {
		t.Fatal("expected an error for a nonexistent submodule, got nil")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected 'not found' in error, got %q", err.Error())
	}
}

func TestUnmarshalSubmodule_InvalidJSON(t *testing.T) {
	_, err := unmarshalSubmodule([]byte(`not json`), "anything")
	if err == nil || !strings.Contains(err.Error(), "unmarshalling module details") {
		t.Errorf("expected unmarshalling error, got %v", err)
	}
}

// --- ValidateModuleID ---
func TestValidateModuleID_ValidFormat(t *testing.T) {
	validIDs := []string{
		"hashicorp/consul/aws/0.1.0",
		"terraform-aws-modules/vpc/aws/3.14.0",
		"namespace/name/provider/1.0.0",
		"hashicorp/consul/aws/0.1.0/submodules",
		"hashicorp/consul/aws/0.1.0/submodules/consul-cluster",
	}

	for _, id := range validIDs {
		err := validateModuleID(id)
		if err != nil {
			t.Errorf("expected no error for valid module ID %q, got %v", id, err)
		}
	}
}

func TestValidateModuleID_InvalidFormat(t *testing.T) {
	testCases := []struct {
		moduleID        string
		name            string
		expectedMessage string
	}{
		{"", "empty string", "invalid module ID format"},
		{"hashicorp", "single part", "invalid module ID format"},
		{"hashicorp/consul", "two parts", "invalid module ID format"},
		{"hashicorp/consul/aws", "three parts", "invalid module ID format"},
		{"hashicorp/consul/aws/1.0.0/extra", "five parts non-submodules", "5-part IDs must end with 'submodules'"},
		{"hashicorp/consul/aws/1.0.0/extra/consul-cluster", "six parts wrong keyword", "6-part IDs must contain 'submodules'"},
		{"hashicorp/consul/aws/1.0.0/submodules/extra/toolong", "seven parts", "invalid module ID format"},
	}

	for _, tc := range testCases {
		err := validateModuleID(tc.moduleID)
		if err == nil {
			t.Fatalf("expected error for %s (%q), got nil", tc.name, tc.moduleID)
		}
		if !strings.Contains(err.Error(), tc.expectedMessage) {
			t.Errorf("case %s: expected error message to contain %q, got %q", tc.name, tc.expectedMessage, err.Error())
		}
	}
}

