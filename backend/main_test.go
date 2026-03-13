package main

import "testing"

func TestMainFunction(t *testing.T) {
	if true != true {
		t.Error("dummy test to ensure main package compiles")
	}
}