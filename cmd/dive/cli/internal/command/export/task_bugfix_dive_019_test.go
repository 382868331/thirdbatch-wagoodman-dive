package export

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixDive019SourceContract(t *testing.T) {
    source, err := os.ReadFile("export.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for idx := 0; idx < len(analysis.Inefficiencies); idx++ {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for idx := 0; idx <= len(analysis.Inefficiencies); idx++ {") {
        t.Fatalf("mutated source contract is still present")
    }
}
