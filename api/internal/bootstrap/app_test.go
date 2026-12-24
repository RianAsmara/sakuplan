package bootstrap

import (
	"testing"

	"go.uber.org/fx"
)

func TestDependencyGraphResolves(t *testing.T) {
	for name, app := range map[string]fx.Option{"api": httpServer(), "worker": worker()} {
		t.Run(name, func(t *testing.T) {
			if err := fx.ValidateApp(app); err != nil {
				t.Fatal(err)
			}
		})
	}
}
