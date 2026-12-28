package api

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/danieldiaz77-LAB/pyd-eventos/apps/api/internal/service"
)

type Comprobador interface{ Ping(context.Context) error }
type Salud struct {
	Body struct {
		Estado string `json:"estado" enum:"ok" example:"ok"`
	}
}

// Nueva arma la API con todas sus rutas. servicio puede ser nil para generar el
// contrato, porque no se atiende ninguna petición.
func Nueva(base Comprobador, servicio *service.Eventos, ambiente string) (*http.ServeMux, huma.API) {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Base técnica PINGESO", "0.0.0")
	config.DocsPath = "/api/docs"
	config.OpenAPIPath = "/api/openapi"
	config.SchemasPath = "/api/schemas"
	if ambiente == "prod" {
		config.DocsPath = ""
		config.OpenAPIPath = ""
		config.SchemasPath = ""
		// No publicar enlaces a esquemas cuando sus rutas estan deshabilitadas.
		config.CreateHooks = nil
	}
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"sesion": {Type: "apiKey", In: "cookie", Name: "sesion", Description: "JWT de Identidad en la cookie de sesión."},
		"bearer": {Type: "http", Scheme: "bearer", BearerFormat: "JWT", Description: "El mismo JWT, para llamadas entre servicios."},
	}
	config.Transformers = append(config.Transformers, ubicarCampoFaltante)
	contrato := humago.New(mux, config)
	// Va antes de registrar las rutas: Huma toma los middlewares al registrar.
	contrato.UseMiddleware(autorizar(contrato))
	huma.Get(contrato, "/healthz", func(ctx context.Context, entrada *struct{}) (*Salud, error) {
		salida := &Salud{}
		salida.Body.Estado = "ok"
		return salida, nil
	})
	huma.Get(contrato, "/readyz", func(ctx context.Context, entrada *struct{}) (*Salud, error) {
		ctx, cancelar := context.WithTimeout(ctx, 5*time.Second)
		defer cancelar()
		if err := base.Ping(ctx); err != nil {
			return nil, huma.Error503ServiceUnavailable("Base de datos no disponible")
		}
		salida := &Salud{}
		salida.Body.Estado = "ok"
		return salida, nil
	})
	m := &manejadores{servicio: servicio}
	m.registrarEventos(contrato)
	m.registrarGastos(contrato)
	m.registrarMercaderia(contrato)
	return mux, contrato
}
