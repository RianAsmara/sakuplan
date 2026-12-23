package bootstrap

import (
	"testing"

	"github.com/sakuplan/api/internal/adapters/httpapi"
	"go.uber.org/fx"
)

func TestDependencyGraphResolves(t *testing.T) {
	if err := fx.ValidateApp(coreProviders(), fx.Provide(newHTTPServices, httpapi.NewServer), fx.Invoke(runHTTPServer)); err != nil {
		t.Fatal(err)
	}
}
