package filetree

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisDive020SourceContract(t *testing.T) {
    source, err := os.ReadFile("path_error.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return \"<unknown file action>\"") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return \"<=unknown file action>\"") {
        t.Fatalf("mutated source contract is still present")
    }
}
