//go:build acceptance

// Package acceptance runs the Gherkin fixtures of the specs as acceptance
// tests, with Godog, on the dedicated Kind cluster (ADR-0006).
package acceptance

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cucumber/godog"

	"github.com/testinfected/katamaran/test/acceptance/harness"
)

func TestFixtures(t *testing.T) {
	kubeconfig := os.Getenv("KUBECONFIG")
	if kubeconfig == "" {
		t.Fatal("KUBECONFIG is not set: run the acceptance tests with `just acceptance`, on the dedicated Kind cluster")
	}
	c, err := harness.Connect(kubeconfig)
	if err != nil {
		t.Fatal(err)
	}
	fixtures, err := filepath.Glob(filepath.Join("..", "..", "specs", "*", "fixtures"))
	if err != nil {
		t.Fatal(err)
	}

	suite := godog.TestSuite{
		Name: "katamaran",
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			newScenario(c).register(sc)
		},
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    fixtures,
			Tags:     "~@wip",
			Strict:   true,
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("acceptance tests failed")
	}
}
