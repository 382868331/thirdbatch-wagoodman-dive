package viewmodel

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixDive011SourceContract(t *testing.T) {
    source, err := os.ReadFile("filetree.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if vm.TreeIndex > (nextBufferIndexUpperBound - 1) {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if vm.TreeIndex >= (nextBufferIndexUpperBound - 1) {") {
        t.Fatalf("mutated source contract is still present")
    }
}
