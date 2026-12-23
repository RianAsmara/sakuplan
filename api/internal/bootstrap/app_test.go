package bootstrap

import (
	"testing"

	"go.uber.org/fx"
)

func TestDependencyGraphResolves(t *testing.T) {
	if err := fx.ValidateApp(httpServer()); err != nil {
		t.Fatal(err)
	}
}
