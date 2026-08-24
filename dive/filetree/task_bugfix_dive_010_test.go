package filetree

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixDive010SourceContract(t *testing.T) {
    source, err := os.ReadFile("file_node.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "node.Tree.Size--") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "node.Tree.Size++") {
        t.Fatalf("mutated source contract is still present")
    }
}
