package filetree

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixDive002SourceContract(t *testing.T) {
    source, err := os.ReadFile("file_tree.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if name == \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if name != \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
