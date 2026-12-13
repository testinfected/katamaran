// Package testenv starts the API server of the envtest tests, with
// Katamaran's CRDs installed (ADR-0006).
package testenv

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
)

// Start starts an API server and etcd, with Katamaran's CRDs installed, and
// returns how to reach and stop them.
func Start() (*rest.Config, func(), error) {
	if os.Getenv("KUBEBUILDER_ASSETS") == "" {
		return nil, nil, errors.New("KUBEBUILDER_ASSETS is not set: run the tests with `just test`, which installs envtest")
	}
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{crds()},
		ErrorIfCRDPathMissing: true,
	}
	cfg, err := env.Start()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to start envtest: %w", err)
	}
	return cfg, func() { _ = env.Stop() }, nil
}

// crds returns the directory of the generated CRDs, whichever package the
// tests run from.
func crds() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "config", "crd")
}
