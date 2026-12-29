package api

import (
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"
)

// Permisos del servicio, como los entrega Identidad en el claim `permisos`.
const (
	permisoConsultar   = "eventos:consultar"
	permisoOperar      = "eventos:operar"
	permisoAdministrar = "eventos:administrar"
)

// extensionPermiso es el campo del contrato donde cada operación declara el
// permiso que exige.
const extensionPermiso = "x-permiso"

// conPermiso completa una operación con lo que el contrato debe decir del
// acceso: el permiso, las dos formas de enviar la sesión y los errores 401 y
// 403, más los otros que tenga la operación.
func conPermiso(permiso string, operacion huma.Operation, errores ...int) huma.Operation {
	operacion.Extensions = map[string]any{extensionPermiso: permiso}
	operacion.Security = []map[string][]string{{"sesion": {}}, {"bearer": {}}}
	operacion.Errors = append([]int{http.StatusUnauthorized, http.StatusForbidden}, errores...)
	return operacion
}

// autorizar compara el `x-permiso` de la operación con los permisos del token.
// Las operaciones que no lo declaran (salud) pasan. Falla cerrada: si Proteger
// no dejó el acceso en el contexto, responde 401.
func autorizar(contrato huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, siguiente func(huma.Context)) {
		permiso, _ := ctx.Operation().Extensions[extensionPermiso].(string)
		if permiso == "" {
			siguiente(ctx)
			return
		}
		quien, identificado := ctx.Context().Value(claveAcceso{}).(acceso)
		switch {
		case !identificado:
			_ = huma.WriteErr(contrato, ctx, http.StatusUnauthorized, "Sesión ausente o inválida")
		case !quien.sinAutenticacion && !slices.Contains(quien.permisos, permiso):
			_ = huma.WriteErr(contrato, ctx, http.StatusForbidden, "Sin permiso para esta operación")
		default:
			siguiente(ctx)
		}
	}
}
