package filetree

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisDive008SourceContract(t *testing.T) {
    source, err := os.ReadFile("file_node.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if node != nil && other == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && node != nil && other == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
