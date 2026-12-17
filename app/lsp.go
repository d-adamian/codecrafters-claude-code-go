package main

import "encoding/json"

func LspFunction(lspClient *LSPClient, operation, filePath string, line, character int) string {
	switch operation {
	case "goToDefinition":
		payload := make(map[string]any)
		payload["filePath"] = filePath
		payload["line"] = line
		payload["character"] = character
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
