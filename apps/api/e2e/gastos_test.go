//go:build e2e

package e2e

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

type datosGasto struct {
	ID           string `json:"id"`
	Tipo         string `json:"tipo"`
	Concepto     string `json:"concepto"`
	Monto        int64  `json:"monto"`
	PagadoDeCaja bool   `json:"pagado_de_caja"`
}

func (g datosGasto) String() string {
	return fmt.Sprintf("%s · %s · %d · de caja: %t", g.Tipo, g.Concepto, g.Monto, g.PagadoDeCaja)
}

type listaGastos struct {
	Gastos []datosGasto `json:"gastos"`
	Total  int          `json:"total"`
}

func TestGastosReal(t *testing.T) {
	cliente := levantarAPI(t, "test")(administrarEventos, operarEventos)
	i := nuevoInforme("Gastos por HTTP")

	var evento, otro datosEvento
	cliente.exigir(201, http.MethodPost, "/api/eventos", feria("Feria", "2027-03-10", "2027-03-12"), &evento)
	cliente.exigir(201, http.MethodPost, "/api/eventos", feria("Otra feria", "2027-03-10", "2027-03-12"), &otro)
	ruta := "/api/eventos/" + evento.ID + "/gastos"

	i.seccion("Registrar")
	var lista listaGastos
	r := cliente.exigir(200, http.MethodGet, ruta, nil, &lista)
	if lista.Gastos == nil {
		t.Fatalf("la lista vacía debe ser [], no null: %s", r.Contenido)
	}
	i.linea("un evento nuevo no tiene gastos: %s, total %d", r, lista.Total)
	var gasto datosGasto
	for n, tipo := range []string{"stand", "patente", "arriendo", "transporte", "estacionamiento", "colacion", "otro"} {
		r = cliente.exigir(201, http.MethodPost, ruta, map[string]any{"tipo": tipo, "concepto": " Pago " + tipo, "monto": n + 1, "pagado_de_caja": n%2 == 0}, &gasto)
		i.linea("crear: %s → %s", r, gasto)
	}

	i.seccion("Rechazos")
	valido := map[string]any{"tipo": "otro", "concepto": "Rechazado", "monto": 1000, "pagado_de_caja": false}
	alCrear := func(nombre string, cuerpo any, campo string) rechazo {
		return rechazo{nombre, http.MethodPost, ruta, cuerpo, 422, campo}
	}
	cliente.comprobarRechazos(i, []rechazo{
		alCrear("monto cero", con(valido, "monto", 0), "body.monto"),
		alCrear("monto negativo", con(valido, "monto", -1), "body.monto"),
		alCrear("monto con decimales", con(valido, "monto", 99.5), "body.monto"),
		alCrear("monto null", `{"tipo":"otro","concepto":"X","monto":null,"pagado_de_caja":false}`, "body.monto"),
		alCrear("sin monto", con(valido, "monto", nil), "body.monto"),
		alCrear("monto más grande de lo permitido", con(valido, "monto", 1e30), "body.monto"),
		alCrear("tipo inventado", con(valido, "tipo", "multa"), "body.tipo"),
		alCrear("concepto solo con espacios", con(valido, "concepto", "  "), "body.concepto"),
		alCrear("concepto de 201 letras", con(valido, "concepto", strings.Repeat("a", 201)), "body.concepto"),
		alCrear("sin pagado_de_caja", con(valido, "pagado_de_caja", nil), "body.pagado_de_caja"),
		alCrear("campo desconocido", con(valido, "iva", 19), "body.iva"),
		{"crear en un evento que no existe", http.MethodPost, "/api/eventos/" + idInexistente + "/gastos", valido, 404, ""},
		{"listar los de un evento que no existe", http.MethodGet, "/api/eventos/" + idInexistente + "/gastos", nil, 404, ""},
		{"borrar uno que no existe", http.MethodDelete, ruta + "/" + idInexistente, nil, 404, ""},
		{"borrar desde otro evento", http.MethodDelete, "/api/eventos/" + otro.ID + "/gastos/" + gasto.ID, nil, 404, ""},
		{"borrar en un evento que no existe", http.MethodDelete, "/api/eventos/" + idInexistente + "/gastos/" + gasto.ID, nil, 404, ""},
		{"borrar con un id que no es UUID", http.MethodDelete, ruta + "/1", nil, 422, "path.gasto_id, path.gasto_id"},
	})
	cliente.exigir(200, http.MethodGet, ruta, nil, &lista)
	i.linea("después de los rechazos siguen los mismos: total %d", lista.Total)

	i.seccion("Eliminar")
	r = cliente.exigir(204, http.MethodDelete, ruta+"/"+strings.ToUpper(gasto.ID), nil, nil)
	i.linea("borrar el último: %s", r)
	i.linea("borrarlo de nuevo: %s", cliente.exigir(404, http.MethodDelete, ruta+"/"+gasto.ID, nil, nil))
	cliente.exigir(200, http.MethodGet, ruta, nil, &lista)
	i.linea("quedan %d", lista.Total)
	for _, g := range lista.Gastos {
		i.linea("%s", g)
	}
	i.comparar(t, "gastos.golden.md")
}
