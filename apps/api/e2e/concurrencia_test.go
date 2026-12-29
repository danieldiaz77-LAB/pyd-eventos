//go:build e2e

package e2e

import (
	"net/http"
	"sync"
	"testing"
)

// simultaneas ejecuta la función n veces a la vez y cuenta los códigos.
func simultaneas(n int, pedir func(numero int) respuestaAPI) map[int]int {
	respuestas := make([]respuestaAPI, n)
	largada := make(chan struct{})
	var grupo sync.WaitGroup
	for numero := range n {
		grupo.Go(func() {
			<-largada
			respuestas[numero] = pedir(numero)
		})
	}
	close(largada)
	grupo.Wait()
	estados := map[int]int{}
	for _, r := range respuestas {
		estados[r.Estado]++
	}
	return estados
}

func TestPeticionesSimultaneasReal(t *testing.T) {
	cliente := levantarAPI(t, "test")(consultarEventos, operarEventos, administrarEventos)
	i := nuevoInforme("Peticiones simultáneas")
	i.seccion("Resultado")

	estados := simultaneas(20, func(int) respuestaAPI {
		return cliente.pedir(http.MethodPost, "/api/eventos", feria("Feria", "2027-03-10", "2027-03-20"), nil)
	})
	var eventos listaEventos
	cliente.exigir(200, http.MethodGet, "/api/eventos", nil, &eventos)
	ids := map[string]bool{}
	for _, evento := range eventos.Eventos {
		ids[evento.ID] = true
	}
	i.linea("20 eventos a la vez: %d creados, %d ids distintos", estados[201], len(ids))
	ruta := "/api/eventos/" + eventos.Eventos[0].ID

	gasto := map[string]any{"tipo": "otro", "concepto": "Gasto", "monto": 1000, "pagado_de_caja": true}
	estados = simultaneas(20, func(int) respuestaAPI {
		return cliente.pedir(http.MethodPost, ruta+"/gastos", gasto, nil)
	})
	var gastos listaGastos
	cliente.exigir(200, http.MethodGet, ruta+"/gastos", nil, &gastos)
	i.linea("20 gastos a la vez: %d creados, %d guardados", estados[201], gastos.Total)

	estados = simultaneas(10, func(int) respuestaAPI {
		return cliente.pedir(http.MethodDelete, ruta+"/gastos/"+gastos.Gastos[0].ID, nil, nil)
	})
	cliente.exigir(200, http.MethodGet, ruta+"/gastos", nil, &gastos)
	i.linea("10 veces borrar el mismo gasto: %d lo borra, %d no lo encuentran, quedan %d", estados[204], estados[404], gastos.Total)

	estados = simultaneas(20, func(numero int) respuestaAPI {
		return cliente.pedir(http.MethodPut, ruta+"/mercaderia/"+productoA, unidades(numero, numero), nil)
	})
	var mercaderia listaMercaderia
	cliente.exigir(200, http.MethodGet, ruta+"/mercaderia", nil, &mercaderia)
	linea := mercaderia.Mercaderia[0]
	i.linea("20 cantidades para el mismo producto: %d aceptadas, %d línea, completa de una sola petición: %t", estados[200], mercaderia.Total, linea.Cargada == linea.Devuelta)

	// Cada cambio es válido por separado, pero juntos dejan el inicio después del
	// fin. Solo se puede aceptar uno.
	aceptados, rechazados := 0, 0
	for range 20 {
		cliente.exigir(200, http.MethodPatch, ruta, map[string]any{"fecha_inicio": "2027-03-10", "fecha_fin": "2027-03-20"}, nil)
		cambios := []map[string]any{{"fecha_inicio": "2027-03-18"}, {"fecha_fin": "2027-03-12"}}
		estados = simultaneas(2, func(numero int) respuestaAPI {
			return cliente.pedir(http.MethodPatch, ruta, cambios[numero], nil)
		})
		aceptados += estados[200]
		rechazados += estados[422]
		var evento datosEvento
		cliente.exigir(200, http.MethodGet, ruta, nil, &evento)
		if evento.FechaFin < evento.FechaInicio {
			t.Errorf("quedaron fechas cruzadas: %s", evento)
		}
	}
	i.linea("20 veces, dos cambios de fecha que no calzan entre sí: %d aceptados, %d rechazados", aceptados, rechazados)
	i.comparar(t, "concurrencia.golden.md")
}
