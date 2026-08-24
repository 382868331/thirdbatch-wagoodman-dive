package layout

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixDive014SourceContract(t *testing.T) {
    source, err := os.ReadFile("manager.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if area != lm.lastHeaderArea {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if area == lm.lastHeaderArea {") {
        t.Fatalf("mutated source contract is still present")
    }
}
