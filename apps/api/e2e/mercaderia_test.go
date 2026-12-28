//go:build e2e

package e2e

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

const (
	productoA = "aaaaaaaa-0000-4000-8000-000000000001"
	productoB = "bbbbbbbb-0000-4000-8000-000000000002"
)

type datosMercaderia struct {
	ProductoID string `json:"producto_id"`
	Cargada    int64  `json:"cargada"`
	Devuelta   int64  `json:"devuelta"`
}

func (m datosMercaderia) String() string {
	return fmt.Sprintf("%s · cargada %d · devuelta %d", m.ProductoID, m.Cargada, m.Devuelta)
}

type listaMercaderia struct {
	Mercaderia []datosMercaderia `json:"mercaderia"`
	Total      int               `json:"total"`
}

func unidades(cargada, devuelta any) map[string]any {
	return map[string]any{"cargada": cargada, "devuelta": devuelta}
}

func TestMercaderiaReal(t *testing.T) {
	cliente := levantarAPI(t, "test")(administrarEventos, operarEventos)
	i := nuevoInforme("Mercadería por HTTP")

	var evento datosEvento
	cliente.exigir(201, http.MethodPost, "/api/eventos", feria("Feria", "2027-03-10", "2027-03-12"), &evento)
	ruta := "/api/eventos/" + evento.ID + "/mercaderia"

	i.seccion("Cargar y devolver")
	var lista listaMercaderia
	r := cliente.exigir(200, http.MethodGet, ruta, nil, &lista)
	if lista.Mercaderia == nil {
		t.Fatalf("la lista vacía debe ser [], no null: %s", r.Contenido)
	}
	i.linea("un evento nuevo no tiene mercadería: %s, total %d", r, lista.Total)
	for _, paso := range []struct {
		nombre, producto  string
		cargada, devuelta int
	}{
		{"cargar el segundo producto", productoB, 5, 0},
		{"cargar el primero", productoA, 40, 0},
		{"registrar lo devuelto", productoA, 40, 3},
		{"repetir la misma petición", productoA, 40, 3},
		{"repetirla con el id en mayúsculas", strings.ToUpper(productoA), 40, 3},
		{"devolver todo", productoB, 5, 5},
	} {
		var linea datosMercaderia
		r = cliente.exigir(200, http.MethodPut, ruta+"/"+paso.producto, unidades(paso.cargada, paso.devuelta), &linea)
		i.linea("%s: %s → %s", paso.nombre, r, linea)
	}

	i.seccion("Rechazos")
	alGuardar := func(nombre string, cuerpo any, campo string) rechazo {
		return rechazo{nombre, http.MethodPut, ruta + "/" + productoA, cuerpo, 422, campo}
	}
	cliente.comprobarRechazos(i, []rechazo{
		alGuardar("devolver más de lo cargado", unidades(40, 41), "body.devuelta"),
		alGuardar("bajar lo cargado a menos de lo devuelto", unidades(2, 3), "body.devuelta"),
		alGuardar("cargada negativa", unidades(-1, 0), "body.cargada"),
		alGuardar("devuelta negativa", unidades(1, -1), "body.devuelta"),
		alGuardar("cargada con decimales", unidades(1.5, 0), "body.cargada"),
		alGuardar("cargada más grande de lo permitido", unidades(1e30, 0), "body.cargada"),
		alGuardar("sin devuelta", con(unidades(1, 0), "devuelta", nil), "body.devuelta"),
		alGuardar("campo desconocido", con(unidades(1, 0), "vendida", 1), "body.vendida"),
		{"producto que no es UUID", http.MethodPut, ruta + "/1", unidades(1, 0), 422, "path.producto_id, path.producto_id"},
		{"guardar en un evento que no existe", http.MethodPut, "/api/eventos/" + idInexistente + "/mercaderia/" + productoA, unidades(1, 0), 404, ""},
		{"listar la de un evento que no existe", http.MethodGet, "/api/eventos/" + idInexistente + "/mercaderia", nil, 404, ""},
	})

	i.seccion("Cómo queda")
	cliente.exigir(200, http.MethodGet, ruta, nil, &lista)
	i.linea("una línea por producto, sin cambios de los rechazos: total %d", lista.Total)
	for _, linea := range lista.Mercaderia {
		i.linea("%s", linea)
	}
	i.comparar(t, "mercaderia.golden.md")
}
