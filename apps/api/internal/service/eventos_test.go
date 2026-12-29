package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/danieldiaz77-LAB/pyd-eventos/apps/api/internal/store"
)

func dia(texto string) time.Time {
	fecha, err := time.Parse(time.DateOnly, texto)
	if err != nil {
		panic(err)
	}
	return fecha
}

func puntero[T any](valor T) *T { return &valor }

func eventoValido() NuevoEvento {
	return NuevoEvento{Nombre: "Feria", Lugar: "Plaza", FechaInicio: dia("2027-03-10"), FechaFin: dia("2027-03-12"), FondoInicial: 50000}
}

// crearEnEstado deja un evento en el estado pedido. El cierre todavía no existe
// en la API, así que se escribe directo en el store.
func crearEnEstado(t *testing.T, estado string) (*Eventos, store.Evento) {
	t.Helper()
	memoria := store.NuevaMemoria()
	servicio := Nuevo(memoria)
	evento, err := servicio.CrearEvento(context.Background(), eventoValido())
	if err != nil {
		t.Fatal(err)
	}
	evento, err = memoria.ActualizarEvento(context.Background(), evento.ID, func(e store.Evento) (store.Evento, error) {
		e.Estado = estado
		return e, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return servicio, evento
}

// exigirCampo comprueba el campo del error, o que no haya error si viene vacío.
func exigirCampo(t *testing.T, err error, campo string) {
	t.Helper()
	var deCampo *ErrorCampo
	errors.As(err, &deCampo)
	if campo == "" && err != nil || campo != "" && (deCampo == nil || deCampo.Campo != campo) {
		t.Fatalf("campo esperado %q, error %v", campo, err)
	}
}

func TestReglasAlCrearEvento(t *testing.T) {
	for _, caso := range []struct {
		nombre  string
		cambiar func(*NuevoEvento)
		campo   string
	}{
		{"válido", func(*NuevoEvento) {}, ""},
		{"de un solo día", func(e *NuevoEvento) { e.FechaFin = e.FechaInicio }, ""},
		{"sin fondo", func(e *NuevoEvento) { e.FondoInicial = 0 }, ""},
		{"nombre en blanco", func(e *NuevoEvento) { e.Nombre = "  " }, "nombre"},
		{"lugar en blanco", func(e *NuevoEvento) { e.Lugar = "\t" }, "lugar"},
		{"fin antes del inicio", func(e *NuevoEvento) { e.FechaFin = dia("2027-03-09") }, "fecha_fin"},
		{"fondo negativo", func(e *NuevoEvento) { e.FondoInicial = -1 }, "fondo_inicial"},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			datos := eventoValido()
			caso.cambiar(&datos)
			evento, err := Nuevo(store.NuevaMemoria()).CrearEvento(context.Background(), datos)
			exigirCampo(t, err, caso.campo)
			if err == nil && evento.Estado != store.EstadoPlanificado {
				t.Fatalf("nació en %q", evento.Estado)
			}
		})
	}
}

func TestReglasAlActualizarEvento(t *testing.T) {
	for _, caso := range []struct {
		nombre  string
		cambios CambiosEvento
		campo   string
	}{
		{"sin cambios", CambiosEvento{}, ""},
		{"pasa a en curso", CambiosEvento{Estado: puntero(store.EstadoEnCurso)}, ""},
		{"no se cierra", CambiosEvento{Estado: puntero(store.EstadoCerrado)}, "estado"},
		{"no vuelve a planificado", CambiosEvento{Estado: puntero(store.EstadoPlanificado)}, "estado"},
		{"inicio después del fin guardado", CambiosEvento{FechaInicio: puntero(dia("2027-03-13"))}, "fecha_inicio"},
		{"fin antes del inicio guardado", CambiosEvento{FechaFin: puntero(dia("2027-03-09"))}, "fecha_fin"},
		{"las dos fechas cruzadas", CambiosEvento{FechaInicio: puntero(dia("2027-04-02")), FechaFin: puntero(dia("2027-04-01"))}, "fecha_fin"},
		{"mueve las dos", CambiosEvento{FechaInicio: puntero(dia("2027-04-01")), FechaFin: puntero(dia("2027-04-02"))}, ""},
		{"nombre en blanco", CambiosEvento{Nombre: puntero(" ")}, "nombre"},
		{"fondo negativo", CambiosEvento{FondoInicial: puntero(int64(-1))}, "fondo_inicial"},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			servicio, antes := crearEnEstado(t, store.EstadoEnCurso)
			_, err := servicio.ActualizarEvento(context.Background(), antes.ID, caso.cambios)
			exigirCampo(t, err, caso.campo)
			if err == nil {
				return
			}
			if despues, _ := servicio.ObtenerEvento(context.Background(), antes.ID); despues != antes {
				t.Fatalf("el rechazo dejó cambios: %+v", despues)
			}
		})
	}
}

func TestEventoCerradoNoSeEdita(t *testing.T) {
	servicio, antes := crearEnEstado(t, store.EstadoCerrado)
	for nombre, cambios := range map[string]CambiosEvento{
		"nombre":   {Nombre: puntero("Otro")},
		"reabrir":  {Estado: puntero(store.EstadoEnCurso)},
		"sin nada": {},
	} {
		if _, err := servicio.ActualizarEvento(context.Background(), antes.ID, cambios); !errors.Is(err, ErrEventoCerrado) {
			t.Errorf("%s: se esperaba evento cerrado, llegó %v", nombre, err)
		}
	}
	if despues, _ := servicio.ObtenerEvento(context.Background(), antes.ID); despues != antes {
		t.Fatalf("el evento cerrado cambió: %+v", despues)
	}
}
