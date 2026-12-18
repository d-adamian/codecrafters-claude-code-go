package main

import (
	"encoding/json"
	"os"
	"testing"
)

var ExtensionToLanguage = map[string]string{
	".py": "python",
}

func TestDidOpenRequest(t *testing.T) {

	fileContent := "import csv"
	tmpDir := t.TempDir()
	filePath := tmpDir + "/test something.py"
	err := os.WriteFile(filePath, []byte(fileContent), 0644)
	if err != nil {
		t.Fatal(err)
	}

	request, err := DidOpenRequest(filePath, ExtensionToLanguage)
	if err != nil {
		t.Fatal(err)
	}

	method := request["method"]
	if method != "textDocument/didOpen" {
		t.Errorf("Expected method to be textDocument/didOpen, got %s", method)
	}

	params := request["params"]
	if params == nil {
		t.Error("Expected params to be non-nil")
	}
	paramsMap := params.(map[string]any)
	textDocument := paramsMap["textDocument"]
	if textDocument == nil {
		t.Error("Expected textDocument to be non-nil")
	}
	textDocumentMap := textDocument.(map[string]any)
	uri := textDocumentMap["uri"]
	expectedUri := "file://" + tmpDir + "/test%20something.py"
	if uri != expectedUri {
		t.Errorf("Expected uri to be %q, got %q", expectedUri, uri)
	}
	text := textDocumentMap["text"]
	if text != fileContent {
		t.Errorf("Expected text to be %q, got %q", fileContent, text)
	}
	languageId := textDocumentMap["languageId"]
	if languageId != "python" {
		t.Errorf("Expected languageId to be python, got %s", languageId)
	}
	version := textDocumentMap["version"]
	if version != 1 {
		t.Errorf("Expected version to be 1, got %d", version)
	}
}

func TestDefinitionRequest(t *testing.T) {
	request := DefinitionRequest("test.py", 4, 11)

	method := request["method"]
	if method != "textDocument/definition" {
		t.Errorf("Expected method to be textDocument/definition, got %s", method)
	}
	params := request["params"]
	if params == nil {
		t.Error("Expected params to be non-nil")
	}
	paramsMap := params.(map[string]any)
	textDocument := paramsMap["textDocument"]
	if textDocument == nil {
		t.Error("Expected textDocument to be non-nil")
	}

	uri := textDocument.(map[string]any)["uri"]
	if uri != "file://test.py" {
		t.Errorf("Expected uri to be file://test.py, got %s", uri)
	}

	position := textDocument.(map[string]any)["position"]
	if position == nil {
		t.Error("Expected position to be non-nil")
	}
	positionMap := position.(map[string]any)
	line := positionMap["line"]
	if line != 4 {
		t.Errorf("Expected line to be 4, got %d", line)
	}
	character := positionMap["character"]
	if character != 11 {
		t.Errorf("Expected character to be 11, got %d", character)
	}
}

func TestParseDefinitionResponse(t *testing.T) {
	responseMap := map[string]any{
		"uri": "file://test.py",
		"range": map[string]any{
			"start": map[string]any{
				"line":      0,
				"character": 4,
			},
			"end": map[string]any{
				"line":      0,
				"character": 9,
			},
		},
	}

	responseMapJson, err := json.Marshal(responseMap)
	if err != nil {
		t.Error(err)
	}

	response, err := ParseDefinitionResponse(responseMapJson)
	if err != nil {
		t.Error(err)
	}

	uri := response.Uri
	if uri != "file://test.py" {
		t.Errorf("Expected uri to be file://test.py, got %s", uri)
	}

	start := response.Range.Start
	if start.Line != 0 || start.Character != 4 {
		t.Errorf("Expected start to be 0:4, got %d:%d", start.Line, start.Character)
	}

	end := response.Range.End
	if end.Line != 0 || end.Character != 9 {
		t.Errorf("Expected end to be 0:9, got %d:%d", end.Line, end.Character)
	}
}
