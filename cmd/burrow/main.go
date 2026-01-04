package main

import (
	"context"
	"os"

	"github.com/sandwich/burrow/internal/burrow"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	app := burrow.NewApp(burrow.BuildInfo{
		Version: version,
		Commit:  commit,
		Date:    date,
	})
	os.Exit(app.Run(context.Background(), os.Args[1:]))
}

