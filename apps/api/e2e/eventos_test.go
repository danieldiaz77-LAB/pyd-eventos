//go:build e2e

package e2e

import (
	"net/http"
	"strings"
	"testing"
)

func feria(nombre, inicio, fin string) map[string]any {
	return map[string]any{"nombre": nombre, "lugar": "Plaza Central", "fecha_inicio": inicio, "fecha_fin": fin, "fondo_inicial": 50000}
}

// con devuelve una copia del cuerpo con un campo cambiado, o sin él si es nil.
func con(cuerpo map[string]any, campo string, valor any) map[string]any {
	copia := map[string]any{}
	for clave, v := range cuerpo {
		copia[clave] = v
	}
	copia[campo] = valor
	if valor == nil {
		delete(copia, campo)
	}
	return copia
}

func TestEventosReal(t *testing.T) {
	admin := levantarAPI(t, "test")(consultarEventos, administrarEventos)
	i := nuevoInforme("Eventos por HTTP")

	i.seccion("Crear y leer")
	var vacia listaEventos
	r := admin.exigir(200, http.MethodGet, "/api/eventos", nil, &vacia)
	if vacia.Eventos == nil {
		t.Fatalf("la lista vacía debe ser [], no null: %s", r.Contenido)
	}
	i.linea("fuera de dev parte sin datos: %d, total %d", r.Estado, vacia.Total)
	var primera, segunda, leida datosEvento
	r = admin.exigir(201, http.MethodPost, "/api/eventos", con(feria("Feria de marzo", "2027-03-10", "2027-03-12"), "nombre", "  Feria de marzo "), &primera)
	if r.Location != "/api/eventos/"+primera.ID {
		t.Fatalf("Location inesperado: %q", r.Location)
	}
	i.linea("crear, quitando espacios de los bordes: %s → %s", r, primera)
	r = admin.exigir(201, http.MethodPost, "/api/eventos", con(feria("Feria de un día", "2027-04-01", "2027-04-01"), "fondo_inicial", 0), &segunda)
	i.linea("crear de un solo día y sin fondo: %s → %s", r, segunda)
	ruta := "/api/eventos/" + primera.ID
	r = admin.exigir(200, http.MethodGet, "/api/eventos/"+strings.ToUpper(primera.ID), nil, &leida)
	i.linea("leer con el id en mayúsculas: %s → %s", r, leida)

	i.seccion("Rechazos al crear")
	valido := feria("Rechazada", "2027-05-01", "2027-05-02")
	alCrear := func(nombre string, cuerpo any, estado int, campo string) rechazo {
		return rechazo{nombre, http.MethodPost, "/api/eventos", cuerpo, estado, campo}
	}
	admin.comprobarRechazos(i, []rechazo{
		alCrear("sin nombre", con(valido, "nombre", nil), 422, "body.nombre"),
		alCrear("nombre vacío", con(valido, "nombre", ""), 422, "body.nombre"),
		alCrear("nombre solo con espacios", con(valido, "nombre", "   "), 422, "body.nombre"),
		alCrear("nombre de 201 letras", con(valido, "nombre", strings.Repeat("a", 201)), 422, "body.nombre"),
		alCrear("lugar solo con espacios", con(valido, "lugar", " "), 422, "body.lugar"),
		alCrear("fecha que no existe", con(valido, "fecha_inicio", "2027-02-30"), 422, "body.fecha_inicio"),
		alCrear("fecha con hora", con(valido, "fecha_fin", "2027-05-02T10:00:00Z"), 422, "body.fecha_fin"),
		alCrear("fin anterior al inicio", con(valido, "fecha_fin", "2027-04-30"), 422, "body.fecha_fin"),
		alCrear("fondo negativo", con(valido, "fondo_inicial", -1), 422, "body.fondo_inicial"),
		alCrear("fondo con decimales", con(valido, "fondo_inicial", 10.5), 422, "body.fondo_inicial"),
		alCrear("fondo como texto", con(valido, "fondo_inicial", "100"), 422, "body.fondo_inicial"),
		alCrear("fondo más grande de lo permitido", con(valido, "fondo_inicial", 1e30), 422, "body.fondo_inicial"),
		alCrear("estado enviado por el cliente", con(valido, "estado", "en_curso"), 422, "body.estado"),
		alCrear("campo repetido en mayúsculas", con(valido, "FONDO_INICIAL", -1), 422, "body.FONDO_INICIAL"),
		alCrear("JSON mal formado", "{", 400, "body"),
	})

	i.seccion("Listar")
	var todos, enCurso listaEventos
	admin.exigir(200, http.MethodGet, "/api/eventos", nil, &todos)
	i.linea("los rechazos no crearon nada: total %d", todos.Total)
	for _, evento := range todos.Eventos {
		i.linea("%s", evento)
	}

	i.seccion("Editar")
	r = admin.exigir(200, http.MethodPatch, ruta, map[string]any{}, &leida)
	i.linea("sin cambios: %s → %s", r, leida)
	r = admin.exigir(200, http.MethodPatch, ruta, map[string]any{"nombre": "Feria renombrada", "lugar": "Parque", "fecha_inicio": "2027-03-11", "fecha_fin": "2027-03-14", "fondo_inicial": 80000}, &leida)
	i.linea("todos los datos: %s → %s", r, leida)
	r = admin.exigir(200, http.MethodPatch, ruta, map[string]any{"estado": "en_curso"}, &leida)
	i.linea("pasar a en curso: %s → %s", r, leida)
	r = admin.exigir(200, http.MethodPatch, ruta, map[string]any{"estado": "en_curso"}, &leida)
	i.linea("repetirlo no cambia nada: %s → %s", r, leida)

	i.seccion("Rechazos al editar")
	alEditar := func(nombre string, cambios map[string]any, campo string) rechazo {
		return rechazo{nombre, http.MethodPatch, ruta, cambios, 422, campo}
	}
	admin.comprobarRechazos(i, []rechazo{
		alEditar("cerrar por PATCH", map[string]any{"estado": "cerrado"}, "body.estado"),
		alEditar("volver a planificado", map[string]any{"estado": "planificado"}, "body.estado"),
		alEditar("inicio después del fin guardado", map[string]any{"fecha_inicio": "2027-03-15"}, "body.fecha_inicio"),
		alEditar("fin antes del inicio guardado", map[string]any{"fecha_fin": "2027-03-10"}, "body.fecha_fin"),
		alEditar("un dato bueno y uno malo", map[string]any{"nombre": "No debe quedar", "fecha_fin": "2027-03-10"}, "body.fecha_fin"),
		alEditar("nombre solo con espacios", map[string]any{"nombre": "  "}, "body.nombre"),
		alEditar("fondo negativo", map[string]any{"fondo_inicial": -1}, "body.fondo_inicial"),
		alEditar("campo desconocido", map[string]any{"id": idInexistente}, "body.id"),
		{"editar uno que no existe", http.MethodPatch, "/api/eventos/" + idInexistente, map[string]any{"nombre": "X"}, 404, ""},
		{"leer uno que no existe", http.MethodGet, "/api/eventos/" + idInexistente, nil, 404, ""},
		{"id que no es UUID", http.MethodGet, "/api/eventos/123", nil, 422, "path.id, path.id"},
		{"id con forma de urn", http.MethodGet, "/api/eventos/urn:uuid:" + primera.ID, nil, 422, "path.id"},
		{"filtro con estado inventado", http.MethodGet, "/api/eventos?estado=abierto", nil, 422, "query.estado"},
	})
	admin.exigir(200, http.MethodGet, ruta, nil, &leida)
	i.linea("después de los rechazos sigue igual: %s", leida)

	i.seccion("Filtrar por estado")
	for _, estado := range []string{"planificado", "en_curso", "cerrado"} {
		admin.exigir(200, http.MethodGet, "/api/eventos?estado="+estado, nil, &enCurso)
		i.linea("%s: total %d", estado, enCurso.Total)
	}
	i.comparar(t, "eventos.golden.md")
}

// Las fechas son días sin hora: la zona horaria del servidor no debe correrlas.
func TestFechasSinZonaHoraria(t *testing.T) {
	for _, zona := range []string{"UTC", "Pacific/Auckland"} {
		t.Run(zona, func(t *testing.T) {
			admin := levantarAPI(t, "test", "TZ="+zona)(consultarEventos, administrarEventos)
			var creado, leido datosEvento
			admin.exigir(201, http.MethodPost, "/api/eventos", feria("Feria", "2027-04-03", "2027-04-04"), &creado)
			admin.exigir(200, http.MethodGet, "/api/eventos/"+creado.ID, nil, &leido)
			if leido.FechaInicio != "2027-04-03" || leido.FechaFin != "2027-04-04" {
				t.Fatalf("la zona %s corrió las fechas: %s", zona, leido)
			}
		})
	}
}
