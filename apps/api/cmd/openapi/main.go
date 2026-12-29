package main

import (
	"github.com/danieldiaz77-LAB/pyd-eventos/apps/api/internal/api"
	"os"
)

func main() {
	_, contrato := api.Nueva(nil, nil, "dev")
	datos, err := contrato.OpenAPI().YAML()
	if err == nil {
		_, err = os.Stdout.Write(datos)
	}
	if err != nil {
		panic(err)
	}
}
