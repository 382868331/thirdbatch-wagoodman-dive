package viewmodel

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixDive018SourceContract(t *testing.T) {
    source, err := os.ReadFile("layer_set_state.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if state.LayerIndex == state.CompareStartIndex {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if state.LayerIndex != state.CompareStartIndex {") {
        t.Fatalf("mutated source contract is still present")
    }
}
