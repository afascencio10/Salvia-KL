package service

import (
	"context"
	"errors"
	"testing"
)

func TestValidarCierreCaso(t *testing.T) {
	previa := AlertasPendientesDelCaso
	defer func() { AlertasPendientesDelCaso = previa }()
	ctx := context.Background()

	AlertasPendientesDelCaso = nil
	if err := validarCierreCaso(ctx, "caso-1"); err != nil {
		t.Errorf("sin la verificación inyectada no debe bloquear: %v", err)
	}

	AlertasPendientesDelCaso = func(context.Context, string) (int64, error) { return 0, nil }
	if err := validarCierreCaso(ctx, "caso-1"); err != nil {
		t.Errorf("sin alertas pendientes se puede cerrar: %v", err)
	}

	AlertasPendientesDelCaso = func(context.Context, string) (int64, error) { return 2, nil }
	if err := validarCierreCaso(ctx, "caso-1"); !errors.Is(err, ErrCasoConAlertaPendiente) {
		t.Errorf("con alertas sin atender debe bloquear, obtuvo: %v", err)
	}

	AlertasPendientesDelCaso = func(context.Context, string) (int64, error) { return 0, errors.New("base caída") }
	if err := validarCierreCaso(ctx, "caso-1"); err == nil || errors.Is(err, ErrCasoConAlertaPendiente) {
		t.Errorf("un fallo de la base no debe confundirse con una alerta pendiente: %v", err)
	}
}
