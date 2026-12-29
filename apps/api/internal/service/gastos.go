package service

import (
	"context"
	"strings"
	"time"

	"github.com/danieldiaz77-LAB/pyd-eventos/apps/api/internal/store"
)

// NuevoGasto son los datos para registrar un gasto. El tipo lo limita el
// contrato con su lista de valores.
type NuevoGasto struct {
	Tipo         string
	Concepto     string
	Monto        int64
	PagadoDeCaja bool
}

// ListarGastos devuelve los gastos de un evento, también si está cerrado.
func (s *Eventos) ListarGastos(ctx context.Context, eventoID string) ([]store.Gasto, error) {
	return s.store.ListarGastos(ctx, eventoID)
}

// CrearGasto registra un gasto en un evento que no esté cerrado.
func (s *Eventos) CrearGasto(ctx context.Context, eventoID string, datos NuevoGasto) (store.Gasto, error) {
	gasto := store.Gasto{
		ID:           nuevoID(),
		Tipo:         datos.Tipo,
		Concepto:     strings.TrimSpace(datos.Concepto),
		Monto:        datos.Monto,
		PagadoDeCaja: datos.PagadoDeCaja,
		CreadoEn:     time.Now().UTC(),
	}
	err := s.store.AgregarGasto(ctx, eventoID, gasto, func(evento store.Evento) error {
		if err := exigirAbierto(evento); err != nil {
			return err
		}
		return revisar(
			regla{gasto.Concepto != "", "concepto", "El concepto no puede estar vacío."},
			regla{gasto.Monto > 0, "monto", "El monto debe ser mayor que cero."},
		)
	})
	return gasto, err
}

// EliminarGasto borra un gasto de un evento que no esté cerrado.
func (s *Eventos) EliminarGasto(ctx context.Context, eventoID, gastoID string) error {
	return s.store.EliminarGasto(ctx, eventoID, gastoID, exigirAbierto)
}
