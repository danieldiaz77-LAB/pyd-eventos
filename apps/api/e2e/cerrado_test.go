//go:build e2e

package e2e

import (
	"net/http"
	"testing"
)

// La API todavía no cierra eventos. El evento cerrado de esta prueba es el de
// los datos de ejemplo, que solo existen con API_ENV=dev.
const (
	eventoCerrado = "e0000000-0000-4000-8000-000000000003"
	gastoCerrado  = "a0000000-0000-4000-8000-000000000004"
)

func TestEventoCerradoReal(t *testing.T) {
	cliente := levantarAPI(t, "dev")(consultarEventos, operarEventos, administrarEventos)
	i := nuevoInforme("Evento cerrado por HTTP")

	ruta := "/api/eventos/" + eventoCerrado
	// ver anota todo lo que se puede leer del evento cerrado.
	ver := func() {
		var evento datosEvento
		var gastos listaGastos
		var mercaderia listaMercaderia
		cliente.exigir(200, http.MethodGet, ruta, nil, &evento)
		cliente.exigir(200, http.MethodGet, ruta+"/gastos", nil, &gastos)
		cliente.exigir(200, http.MethodGet, ruta+"/mercaderia", nil, &mercaderia)
		i.linea("%s", evento)
		for _, gasto := range gastos.Gastos {
			i.linea("gasto: %s", gasto)
		}
		for _, linea := range mercaderia.Mercaderia {
			i.linea("mercadería: %s", linea)
		}
	}

	i.seccion("Datos de ejemplo")
	var lista listaEventos
	cliente.exigir(200, http.MethodGet, "/api/eventos", nil, &lista)
	for _, evento := range lista.Eventos {
		i.linea("%s", evento)
	}

	i.seccion("Se puede leer")
	ver()

	i.seccion("No se puede cambiar")
	gasto := map[string]any{"tipo": "otro", "concepto": "Tardío", "monto": 1000, "pagado_de_caja": true}
	cliente.comprobarRechazos(i, []rechazo{
		{"editar sus datos", http.MethodPatch, ruta, map[string]any{"nombre": "Otro"}, 422, "path.id"},
		{"reabrirlo", http.MethodPatch, ruta, map[string]any{"estado": "en_curso"}, 422, "path.id"},
		{"agregar un gasto", http.MethodPost, ruta + "/gastos", gasto, 422, "path.id"},
		{"borrar un gasto", http.MethodDelete, ruta + "/gastos/" + gastoCerrado, nil, 422, "path.id"},
		{"cambiar mercadería existente", http.MethodPut, ruta + "/mercaderia/c0000000-0000-4000-8000-000000000001", unidades(40, 10), 422, "path.id"},
		{"agregar mercadería", http.MethodPut, ruta + "/mercaderia/" + productoA, unidades(1, 0), 422, "path.id"},
	})

	i.seccion("Sigue igual después de los rechazos")
	ver()
	i.comparar(t, "cerrado.golden.md")
}

// En prod no puede aparecer ningún dato ficticio. TestEventosReal comprueba lo
// mismo en test.
func TestProdSinDatosDeEjemplo(t *testing.T) {
	cliente := levantarAPI(t, "prod")(consultarEventos)
	var lista listaEventos
	cliente.exigir(200, http.MethodGet, "/api/eventos", nil, &lista)
	if lista.Total != 0 || len(lista.Eventos) != 0 {
		t.Fatalf("prod partió con datos: %+v", lista)
	}
}
