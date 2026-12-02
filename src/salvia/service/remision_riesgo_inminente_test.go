package service

import (
	"context"
	"errors"
	"testing"
)

func TestCrearRemisionRiesgoInminenteValida(t *testing.T) {
	s := &formService{}
	ctx := context.Background()
	cases := []struct {
		name string
		in   RemisionRiesgoInminenteInput
		want error
	}{
		{"sin caso", RemisionRiesgoInminenteInput{ActorID: "a", Destination: "medidas", Medidas: []string{"alojamiento"}}, ErrAlertaInminenteInvalida},
		{"sin actor", RemisionRiesgoInminenteInput{CaseID: "c", Destination: "medidas", Medidas: []string{"alojamiento"}}, ErrAlertaInminenteInvalida},
		{"destino inválido", RemisionRiesgoInminenteInput{CaseID: "c", ActorID: "a", Destination: "otro"}, ErrAlertaInminenteInvalida},
		{"medidas sin medida", RemisionRiesgoInminenteInput{CaseID: "c", ActorID: "a", Destination: "medidas", Medidas: []string{" "}}, ErrAlertaInminenteSinMedidas},
	}
	for _, c := range cases {
		if _, err := s.CrearRemisionRiesgoInminente(ctx, c.in); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, quería %v", c.name, err, c.want)
		}
	}
}
