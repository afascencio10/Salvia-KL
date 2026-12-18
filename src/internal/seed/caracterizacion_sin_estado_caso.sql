-- AJU-9 (9 dic): quita de la sección "Resultado de la caracterización"
-- la pregunta "Estado del caso: Caracterizado" (Caracterizado / No caracterizado). No
-- tenía efecto: la remisión pasa a "caracterizado" cuando la entrevista se completa
-- (completeEntrevistaCaracterizacion) y mientras no se complete sigue sin caracterizar.
-- Borrado lógico: las respuestas ya guardadas (salvia.answer) no se tocan.
-- Idempotente. Si el formulario no existe, no hace nada.
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM salvia.form
     WHERE id = 'f1a2c3d4-5e6f-4a1b-8c2d-3e4f5a6b7c8d' AND deleted_at IS NULL
  ) THEN
    RETURN;
  END IF;

  UPDATE salvia.question
     SET deleted_at = now()
   WHERE id = 'c0000001-0000-4000-8000-000000000906'
     AND form_id = 'f1a2c3d4-5e6f-4a1b-8c2d-3e4f5a6b7c8d'
     AND deleted_at IS NULL;
END $$;
