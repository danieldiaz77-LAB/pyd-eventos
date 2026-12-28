//go:build e2e

package e2e

import (
	"net/http"
	"testing"
	"time"
)

// TestAccesoReal prueba cada operación con cada tipo de token. Primero van todos
// los rechazos y al final se lee que ninguno dejó cambios.
func TestAccesoReal(t *testing.T) {
	jwks, firmar := servidorJWKS(t)
	_, firmarConOtraLlave := servidorJWKS(t)
	t.Cleanup(iniciar(t, "test", baseDePrueba(t), "AUTH_JWKS_URL="+jwks))
	todos := []string{consultarEventos, operarEventos, administrarEventos}
	con := func(token string) clienteAPI { return clienteAPI{t: t, token: token} }
	completo := con(firmar(time.Hour, todos...))

	var evento datosEvento
	var gasto datosGasto
	nuevoGasto := map[string]any{"tipo": "otro", "concepto": "Previo", "monto": 1000, "pagado_de_caja": true}
	completo.exigir(201, http.MethodPost, "/api/eventos", feria("Protegida", "2027-03-10", "2027-03-12"), &evento)
	ruta := "/api/eventos/" + evento.ID
	completo.exigir(201, http.MethodPost, ruta+"/gastos", nuevoGasto, &gasto)
	completo.exigir(200, http.MethodPut, ruta+"/mercaderia/"+productoA, unidades(10, 1), nil)

	operaciones := []struct {
		metodo, ruta, nombre string
		cuerpo               any
		permiso              string
		exito                int
	}{
		{http.MethodGet, "/api/eventos", "/api/eventos", nil, consultarEventos, 200},
		{http.MethodPost, "/api/eventos", "/api/eventos", feria("Intrusa", "2027-03-10", "2027-03-12"), administrarEventos, 201},
		{http.MethodGet, ruta, "/api/eventos/{id}", nil, consultarEventos, 200},
		{http.MethodPatch, ruta, "/api/eventos/{id}", map[string]any{"nombre": "Alterada"}, administrarEventos, 200},
		{http.MethodGet, ruta + "/gastos", "/api/eventos/{id}/gastos", nil, operarEventos, 200},
		{http.MethodPost, ruta + "/gastos", "/api/eventos/{id}/gastos", nuevoGasto, operarEventos, 201},
		{http.MethodGet, ruta + "/mercaderia", "/api/eventos/{id}/mercaderia", nil, operarEventos, 200},
		{http.MethodPut, ruta + "/mercaderia/" + productoA, "/api/eventos/{id}/mercaderia/{producto_id}", unidades(99, 9), operarEventos, 200},
		{http.MethodDelete, ruta + "/gastos/" + gasto.ID, "/api/eventos/{id}/gastos/{gasto_id}", nil, operarEventos, 204},
	}

	i := nuevoInforme("Acceso por operación")
	i.seccion("Rechazos")
	for _, op := range operaciones {
		// Todos los permisos del servicio menos el que pide la operación.
		var equivocados []string
		for _, permiso := range todos {
			if permiso != op.permiso {
				equivocados = append(equivocados, permiso)
			}
		}
		estados := map[string]int{}
		for _, caso := range []struct {
			nombre, token string
			esperado      int
		}{
			{"sin token", "", 401},
			{"vencido", firmar(-time.Minute, todos...), 401},
			{"firmado con otra llave", firmarConOtraLlave(time.Hour, todos...), 401},
			{"sin permisos", firmar(time.Hour), 403},
			{"con los otros permisos", firmar(time.Hour, equivocados...), 403},
		} {
			r := con(caso.token).pedir(op.metodo, op.ruta, op.cuerpo, nil)
			estados[caso.nombre] = r.Estado
			if r.Estado != caso.esperado {
				t.Errorf("%s %s %s: esperado %d, recibido %d", op.metodo, op.nombre, caso.nombre, caso.esperado, r.Estado)
			}
		}
		i.linea("%s %s: sin token %d, vencido %d, otra llave %d, sin permisos %d, con los otros permisos %d", op.metodo, op.nombre,
			estados["sin token"], estados["vencido"], estados["firmado con otra llave"], estados["sin permisos"], estados["con los otros permisos"])
	}

	i.seccion("Los rechazos no dejaron cambios")
	var eventos listaEventos
	var gastos listaGastos
	var mercaderia listaMercaderia
	completo.exigir(200, http.MethodGet, "/api/eventos", nil, &eventos)
	completo.exigir(200, http.MethodGet, ruta+"/gastos", nil, &gastos)
	completo.exigir(200, http.MethodGet, ruta+"/mercaderia", nil, &mercaderia)
	i.linea("eventos: %d", eventos.Total)
	for _, e := range eventos.Eventos {
		i.linea("%s", e)
	}
	i.linea("gastos: %d", gastos.Total)
	for _, linea := range mercaderia.Mercaderia {
		i.linea("%s", linea)
	}

	i.seccion("Solo con el permiso correcto")
	for _, op := range operaciones {
		r := con(firmar(time.Hour, op.permiso)).exigir(op.exito, op.metodo, op.ruta, op.cuerpo, nil)
		i.linea("%s %s con %s: %s", op.metodo, op.nombre, op.permiso, r)
	}
	i.comparar(t, "acceso.golden.md")
}

// Sin AUTH_JWKS_URL, que solo se permite en dev y test, no se pide sesión.
func TestSinJWKSNoPideSesion(t *testing.T) {
	t.Cleanup(iniciar(t, "test", baseDePrueba(t)))
	clienteAPI{t: t}.exigir(201, http.MethodPost, "/api/eventos", feria("Local", "2027-03-10", "2027-03-12"), nil)
}
