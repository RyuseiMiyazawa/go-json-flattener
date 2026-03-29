package main

import "testing"

func TestFlattenJSON(t *testing.T) {
	result, err := flattenJSON(`{"user":{"name":"Alice","age":20}}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result["user.name"] != "Alice" {
		t.Fatalf("expected user.name to be Alice, got %v", result["user.name"])
	}

	if result["user.age"] != float64(20) {
		t.Fatalf("expected user.age to be 20, got %v", result["user.age"])
	}
}
