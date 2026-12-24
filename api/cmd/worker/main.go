// Command worker runs background jobs: account deletion and reminders.
package main

import "github.com/sakuplan/api/internal/bootstrap"

func main() {
	bootstrap.NewWorker().Run()
}
