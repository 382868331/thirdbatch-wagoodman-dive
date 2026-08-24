package ci

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisDive016SourceContract(t *testing.T) {
    source, err := os.ReadFile("rules.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if analysis.WastedBytes > r.threshold {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if analysis.WastedBytes >= r.threshold {") {
        t.Fatalf("mutated source contract is still present")
    }
}
