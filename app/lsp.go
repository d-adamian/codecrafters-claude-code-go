package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
)

type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

type DefinitionResponse struct {
	Uri   string `json:"uri"`
	Range Range  `json:"range"`
}

func LspFunction(lspClient *LSPClient, operation, filePath string, line, character int) string {
	switch operation {
	case "goToDefinition":
		err := notifyDidOpen(lspClient, filePath)
		if err != nil {
			return err.Error()
		}

		definitionResponse, err := requestDefinition(lspClient, filePath, line-1, character-1)
		if err != nil {
			return err.Error()
		}

		start := definitionResponse.Range.Start
		resultUri, err := url.Parse(definitionResponse.Uri)
		if err != nil {
			return err.Error()
		}

		result := fmt.Sprintf("Defined in %s:%d:%d", resultUri.Path, start.Line+1, start.Character+1)

		return result
	default:
		return "Operation " + operation + " not supported"
	}
}

func encodeFileUrl(filePath string) string {
	url := url.URL{
		Path:   filePath,
		Scheme: "file",
	}
	return url.String()
}

func DidOpenRequest(filePath string, extensionToLanguage map[string]string) (map[string]any, error) {
	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	payload := make(map[string]any)
	payload["jsonrpc"] = "2.0"
	payload["method"] = "textDocument/didOpen"
	params := make(map[string]any)
	textDocument := make(map[string]any)

	textDocument["uri"] = encodeFileUrl(filePath)
	textDocument["languageId"] = extensionToLanguage[filepath.Ext(filePath)]
	textDocument["version"] = 1
	textDocument["text"] = string(fileContent)
	params["textDocument"] = textDocument
	payload["params"] = params
	return payload, nil
}

func notifyDidOpen(lspClient *LSPClient, filePath string) error {
	payload, err := DidOpenRequest(filePath, lspClient.ExtensionToLanguage)
	if err != nil {
		return err
	}

	_, err = lspClient.Call("notify", payload)
	return err
}

func DefinitionRequest(filePath string, line, character int) map[string]any {
	payload := make(map[string]any)
	payload["jsonrpc"] = "2.0"
	payload["method"] = "textDocument/definition"
	params := make(map[string]any)
	textDocument := make(map[string]any)
	textDocument["uri"] = encodeFileUrl(filePath)
	position := make(map[string]any)
	position["line"] = line
	position["character"] = character
	textDocument["position"] = position
	params["textDocument"] = textDocument
	payload["params"] = params
	return payload
}

func requestDefinition(lspClient *LSPClient, filePath string, line, character int) (DefinitionResponse, error) {
	payload := DefinitionRequest(filePath, line, character)
	response, err := lspClient.Call("request", payload)

	parsedResponse, err := ParseDefinitionResponse(response)
	return parsedResponse, err
}

func ParseDefinitionResponse(response json.RawMessage) (DefinitionResponse, error) {
	responseJson, err := json.Marshal(response)
	definitionResponse := DefinitionResponse{}
	err = json.Unmarshal(responseJson, &definitionResponse)
	return definitionResponse, err

}
