package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

func flatten(prefix string, value any, out map[string]any) {
	switch typed := value.(type) {
	case map[string]any:
		for key, nested := range typed {
			next := key
			if prefix != "" {
				next = prefix + "." + key
			}
			flatten(next, nested, out)
		}
	default:
		out[prefix] = typed
	}
}

func flattenJSON(input string) (map[string]any, error) {
	var payload map[string]any
	if err := json.Unmarshal([]byte(input), &payload); err != nil {
		return nil, err
	}
	result := map[string]any{}
	flatten("", payload, result)
	return result, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go-json-flattener '{\"key\":\"value\"}'")
		return
	}

	result, err := flattenJSON(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	keys := make([]string, 0, len(result))
	for key := range result {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		fmt.Printf("%s=%v\n", key, result[key])
	}
}
