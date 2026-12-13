package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func logJson(value any) {
	jsonData, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Fprintln(os.Stderr, string(jsonData))
}
