package bootstrap

import (
	"bufio"
	"context"
	"errors"
	"io"
	"time"

	"github.com/sakuplan/api/internal/application"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

// SetPassword replaces the password of the user with this email by the first
// line of in, using the same wiring as the API.
func SetPassword(email string, in io.Reader) error {
	line := bufio.NewScanner(in)
	if !line.Scan() {
		return errors.New("no password on standard input")
	}
	var auth *application.AuthService
	app := fx.New(coreProviders(), fx.WithLogger(func() fxevent.Logger { return fxevent.NopLogger }), fx.Populate(&auth))
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := app.Start(ctx); err != nil {
		return err
	}
	defer func() { _ = app.Stop(ctx) }()
	return auth.SetPassword(ctx, email, line.Text())
}
