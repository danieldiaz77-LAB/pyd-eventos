package service

import (
	"context"
	"errors"
	"testing"

	"github.com/danieldiaz77-LAB/pyd-eventos/apps/api/internal/store"
)

func TestReglasDeMercaderia(t *testing.T) {
	for _, caso := range []struct {
		nombre            string
		cargada, devuelta int64
		campo             string
	}{
		{"nada", 0, 0, ""},
		{"vuelve una parte", 40, 3, ""},
		{"vuelve todo", 40, 40, ""},
		{"vuelve más de lo cargado", 40, 41, "devuelta"},
		{"cargada negativa", -1, 0, "cargada"},
		{"devuelta negativa", 0, -1, "devuelta"},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			servicio, evento := crearEnEstado(t, store.EstadoEnCurso)
			err := servicio.GuardarMercaderia(context.Background(), evento.ID, store.Mercaderia{ProductoID: "p", Cargada: caso.cargada, Devuelta: caso.devuelta})
			exigirCampo(t, err, caso.campo)
			lineas, _ := servicio.ListarMercaderia(context.Background(), evento.ID)
			if (err == nil) != (len(lineas) == 1) {
				t.Fatalf("error %v con %d líneas guardadas", err, len(lineas))
			}
		})
	}
}

func TestEventoCerradoNoCambiaSuMercaderia(t *testing.T) {
	servicio, evento := crearEnEstado(t, store.EstadoCerrado)
	err := servicio.GuardarMercaderia(context.Background(), evento.ID, store.Mercaderia{ProductoID: "p", Cargada: 1})
	if !errors.Is(err, ErrEventoCerrado) {
		t.Errorf("se esperaba evento cerrado, llegó %v", err)
	}
	if lineas, _ := servicio.ListarMercaderia(context.Background(), evento.ID); len(lineas) != 0 {
		t.Fatalf("quedó mercadería: %+v", lineas)
	}
}
