package main

import (
	"github.com/danieldiaz77-LAB/pyd-eventos/apps/api/internal/api"
	"os"
)

func main() {
	_, contrato := api.Nueva(nil, nil, "dev")
	datos, err := contrato.OpenAPI().YAML()
	if err != nil {
		panic(err)
	}
	if _, err = os.Stdout.Write(datos); err != nil {
		panic(err)
	}
}
