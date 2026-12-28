package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

func TestAutorizarSegunPermisoDeclarado(t *testing.T) {
	mux := http.NewServeMux()
	contrato := humago.New(mux, huma.DefaultConfig("prueba", "0"))
	contrato.UseMiddleware(autorizar(contrato))
	responder := func(context.Context, *struct{}) (*struct{}, error) { return nil, nil }
	huma.Register(contrato, huma.Operation{OperationID: "abierta", Method: http.MethodGet, Path: "/abierta"}, responder)
	huma.Register(contrato, conPermiso(permisoOperar, huma.Operation{OperationID: "operar", Method: http.MethodGet, Path: "/operar"}), responder)

	for _, caso := range []struct {
		nombre, ruta string
		acceso       *acceso
		esperado     int
	}{
		{"sin x-permiso no exige nada", "/abierta", nil, http.StatusNoContent},
		{"sin pasar por Proteger falla cerrada", "/operar", nil, http.StatusUnauthorized},
		{"token sin permisos", "/operar", &acceso{}, http.StatusForbidden},
		{"administrar no incluye operar", "/operar", &acceso{permisos: []string{permisoAdministrar}}, http.StatusForbidden},
		{"permiso correcto", "/operar", &acceso{permisos: []string{permisoConsultar, permisoOperar}}, http.StatusNoContent},
		{"autenticación apagada en dev", "/operar", &acceso{sinAutenticacion: true}, http.StatusNoContent},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			peticion := httptest.NewRequest(http.MethodGet, caso.ruta, nil)
			if caso.acceso != nil {
				peticion = conAcceso(peticion, *caso.acceso)
			}
			respuesta := httptest.NewRecorder()
			mux.ServeHTTP(respuesta, peticion)
			if respuesta.Code != caso.esperado {
				t.Fatalf("esperado %d, recibido %d: %s", caso.esperado, respuesta.Code, respuesta.Body)
			}
		})
	}
}
