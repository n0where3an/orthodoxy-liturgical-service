package main

import (
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/admin"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/cli"
)

func main() {
	cli.Run(map[string]cli.Command{
		"migrate": admin.Migrate,
		"import":  admin.Import,
		"temples": admin.Temples,
		"german":  admin.German,
	}, "migrate | import | temples | german")
}
