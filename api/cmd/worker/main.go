// Command worker runs background jobs such as account deletion.
package main

import "github.com/sakuplan/api/internal/bootstrap"

func main() {
	bootstrap.NewWorker().Run()
}
