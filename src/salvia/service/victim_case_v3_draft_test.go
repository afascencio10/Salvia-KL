package service

import (
	"context"
	"testing"

	"bitsflow/internal/repository"
)

// fakeVictimCaseV3RepoBug1 solo necesita responder UpdateStatusIfCurrent: es lo
// único que draftFlushRepoV3 llama en este test.
type fakeVictimCaseV3RepoBug1 struct {
	repository.VictimCaseV3Repository
}

func (f *fakeVictimCaseV3RepoBug1) UpdateStatusIfCurrent(ctx context.Context, icode, expectedCurrent, newStatus string) error {
	return nil
}

// TestDraftFlushRepoV3_UpdateStatusIfCurrent_FlushDispatch cubre BUG-1: antes el
// vaciado (y, con él, la creación de remisiones) solo se enganchaba a bo->in, que
// es automático al completar la tríada y pasa casi siempre ANTES de que el
// agente responda GS_5/GS_6 en el módulo GS. Ahora bo->in materializa sin crear
// remisiones (finalize=false) y el "Finalizar registro" real (in->te) es quien
// las crea (finalize=true) -- cualquier otra transición no debe disparar el
// vaciado en absoluto.
func TestDraftFlushRepoV3_UpdateStatusIfCurrent_FlushDispatch(t *testing.T) {
	cases := []struct {
		name             string
		expectedCurrent  string
		newStatus        string
		wantCalled       bool
		wantExpectStatus string
		wantFinalize     bool
	}{
		{"bo_to_in_materializa_sin_remisiones", statusBorradorV3, statusIniciadoV3, true, statusBorradorV3, false},
		{"in_to_te_finaliza_y_crea_remisiones", statusIniciadoV3, statusTerminadoV3, true, statusIniciadoV3, true},
		{"in_a_bo_no_dispara_vaciado", statusIniciadoV3, statusBorradorV3, false, "", false},
		{"bo_a_te_no_dispara_vaciado", statusBorradorV3, statusTerminadoV3, false, "", false},
		{"te_a_in_no_dispara_vaciado", statusTerminadoV3, statusIniciadoV3, false, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var called bool
			var gotExpectStatus string
			var gotFinalize bool
			repo := &draftFlushRepoV3{
				VictimCaseV3Repository: &fakeVictimCaseV3RepoBug1{},
				flush: func(ctx context.Context, icode, expectedStatus string, finalize bool) error {
					called, gotExpectStatus, gotFinalize = true, expectedStatus, finalize
					return nil
				},
			}
			if err := repo.UpdateStatusIfCurrent(context.Background(), "icode-1", tc.expectedCurrent, tc.newStatus); err != nil {
				t.Fatalf("UpdateStatusIfCurrent: %v", err)
			}
			if called != tc.wantCalled {
				t.Fatalf("flush llamado = %v, quería %v", called, tc.wantCalled)
			}
			if !tc.wantCalled {
				return
			}
			if gotExpectStatus != tc.wantExpectStatus {
				t.Errorf("expectedStatus = %q, quería %q", gotExpectStatus, tc.wantExpectStatus)
			}
			if gotFinalize != tc.wantFinalize {
				t.Errorf("finalize = %v, quería %v", gotFinalize, tc.wantFinalize)
			}
		})
	}
}
