package main

import (
	restbooksserver "github.com/krisctl/books/internal/apps/server"
)

func main() {
	app := restbooksserver.NewApp()
	app.Start()
	app.Shutdown()
}
