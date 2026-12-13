//go:build acceptance

package harness

import (
	"errors"
	"time"

	"github.com/onsi/gomega"
)

// How long a step waits for the cluster to reach the state it expects, and
// how often it looks.
const (
	timeout  = 30 * time.Second
	interval = 250 * time.Millisecond
)

// failure is a failed Gomega assertion in a step.
type failure string

// Check runs assertions with a Gomega whose failures become the step's
// error, so a step reads like a test (ADR-0013).
func Check(assertions func(g gomega.Gomega)) (err error) {
	defer func() {
		if r := recover(); r != nil {
			f, ok := r.(failure)
			if !ok {
				panic(r)
			}
			err = errors.New(string(f))
		}
	}()
	assertions(gomega.NewGomega(func(message string, _ ...int) {
		panic(failure(message))
	}))
	return nil
}

// Eventually checks that assertions pass within the step timeout.
func Eventually(assertions func(g gomega.Gomega)) error {
	return Check(func(g gomega.Gomega) {
		g.Eventually(assertions).WithTimeout(timeout).WithPolling(interval).Should(gomega.Succeed())
	})
}
