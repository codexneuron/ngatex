package main

import (
	"fmt"
	"os"

	"github.com/saim-sahabir/ngatex/internal/cli"
	"github.com/saim-sahabir/ngatex/internal/monitoring"
	"github.com/saim-sahabir/ngatex/internal/uiapi"
	"github.com/saim-sahabir/ngatex/web"
)

func main() {
	// Initialize tracing
	monitoring.InitTracing()

	// Set the embedded web assets for the dashboard.
	uiapi.SetWebFS(web.Assets)

	if err := cli.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
