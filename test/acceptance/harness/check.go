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
	// settle is how long a state must hold once reached, for Katamaran to
	// have acted on what was applied
	settle = 2 * time.Second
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

// Settles checks that assertions pass within the step timeout, then keep
// passing while the cluster settles: the state reached is the one the
// cluster stays in, not one Katamaran hasn't acted on yet. Once
// Applications report the generation they reconciled, steps wait for it
// instead.
func Settles(assertions func(g gomega.Gomega)) error {
	return Check(func(g gomega.Gomega) {
		g.Eventually(assertions).WithTimeout(timeout).WithPolling(interval).Should(gomega.Succeed())
		g.Consistently(assertions).WithTimeout(settle).WithPolling(interval).Should(gomega.Succeed())
	})
}
