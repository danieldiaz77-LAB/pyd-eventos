package service

import (
	"context"
	"errors"
	"testing"

	"github.com/danieldiaz77-LAB/pyd-eventos/apps/api/internal/store"
)

func TestReglasDeGastos(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		gasto  NuevoGasto
		campo  string
	}{
		{"válido", NuevoGasto{Tipo: "stand", Concepto: "Arriendo del stand", Monto: 1}, ""},
		{"monto cero", NuevoGasto{Tipo: "stand", Concepto: "Stand", Monto: 0}, "monto"},
		{"monto negativo", NuevoGasto{Tipo: "stand", Concepto: "Stand", Monto: -500}, "monto"},
		{"concepto en blanco", NuevoGasto{Tipo: "stand", Concepto: "  ", Monto: 500}, "concepto"},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			servicio, evento := crearEnEstado(t, store.EstadoPlanificado)
			_, err := servicio.CrearGasto(context.Background(), evento.ID, caso.gasto)
			exigirCampo(t, err, caso.campo)
			gastos, _ := servicio.ListarGastos(context.Background(), evento.ID)
			if (err == nil) != (len(gastos) == 1) {
				t.Fatalf("error %v con %d gastos guardados", err, len(gastos))
			}
		})
	}
}

func TestEventoCerradoNoCambiaSusGastos(t *testing.T) {
	ctx := context.Background()
	memoria := store.NuevaMemoria()
	cerrado := store.Evento{ID: nuevoID(), Estado: store.EstadoCerrado}
	gasto := store.Gasto{ID: nuevoID(), Tipo: "otro", Concepto: "Previo", Monto: 1000}
	if err := memoria.CrearEvento(ctx, cerrado); err != nil {
		t.Fatal(err)
	}
	if err := memoria.AgregarGasto(ctx, cerrado.ID, gasto, func(store.Evento) error { return nil }); err != nil {
		t.Fatal(err)
	}
	servicio := Nuevo(memoria)
	if _, err := servicio.CrearGasto(ctx, cerrado.ID, NuevoGasto{Tipo: "otro", Concepto: "Nuevo", Monto: 1}); !errors.Is(err, ErrEventoCerrado) {
		t.Errorf("crear: %v", err)
	}
	if err := servicio.EliminarGasto(ctx, cerrado.ID, gasto.ID); !errors.Is(err, ErrEventoCerrado) {
		t.Errorf("eliminar: %v", err)
	}
	if gastos, _ := servicio.ListarGastos(ctx, cerrado.ID); len(gastos) != 1 || gastos[0] != gasto {
		t.Fatalf("los gastos cambiaron: %+v", gastos)
	}
}
