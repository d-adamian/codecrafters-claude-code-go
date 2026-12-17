package main

import "encoding/json"

func LspFunction(lspClient *LSPClient, operation, filePath string, line, character int) string {
	switch operation {
	case "goToDefinition":
		payload := make(map[string]any)
		payload["jsonrpc"] = "2.0"
		payload["id"] = 1
		payload["method"] = operation
		params := make(map[string]any)
		textDocument := make(map[string]any)
		textDocument["uri"] = filePath
		position := make(map[string]any)
		position["line"] = line
		position["character"] = character
		textDocument["position"] = position
		params["textDocument"] = textDocument
		payload["params"] = params
		response, err := lspClient.Call(operation, payload)
		if err != nil {
			return err.Error()
		}
		bytes, err := json.Marshal(response)
		if err != nil {
			return err.Error()
		}
		return string(bytes)
	default:
		return "Operation " + operation + " not supported"
	}
}
