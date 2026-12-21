// Command liturgy plans and renders services and serves them over HTTP.
package main

import (
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/backend"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/cli"
)

func main() {
	cli.Run(map[string]cli.Command{
		"plan":   backend.Plan,
		"render": backend.Render,
		"serve":  backend.Serve,
	}, "plan | render | serve")
}
