package tests

import (
    "testing"
    "github.com/sdesina/go-facter/facts"
)

type testFact struct{}
func (testFact) Name() string { return "tf" }
func (testFact) Collect() (interface{}, error) { return map[string]string{"ok":"1"}, nil }

func TestRegister(t *testing.T) {
    facts.Register(testFact{})
    names := facts.ListProviderNames()
    found := false
    for _, n := range names {
        if n == "tf" { found = true; break }
    }
    if !found { t.Fatalf("expected tf provider") }
}

