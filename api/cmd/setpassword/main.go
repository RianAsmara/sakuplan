// Command setpassword replaces a user's password: setpassword <email>, with the
// new password as the only line of standard input. It is run by the operator on
// the server (deploy/staging/scripts/set-password.sh).
package main

import (
	"fmt"
	"os"

	"github.com/sakuplan/api/internal/bootstrap"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: setpassword <email> < password")
		os.Exit(2)
	}
	if err := bootstrap.SetPassword(os.Args[1], os.Stdin); err != nil {
		fmt.Fprintln(os.Stderr, "password not changed:", err)
		os.Exit(1)
	}
}
