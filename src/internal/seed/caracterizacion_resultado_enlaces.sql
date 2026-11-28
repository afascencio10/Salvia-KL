-- Sección "Resultado de la caracterización": la URL única de documentos se
-- separa en dos preguntas, enlace de la remisión a Cruz Roja y enlace de la
-- declaración juramentada. Reemplazan los dos campos de enlace del modal; al
-- guardar la entrevista el backend los copia al form_data de la tarea
-- (enlaceCruzRoja / enlaceDeclaracion).
-- La pregunta vieja se borra de forma lógica (sus respuestas se conservan).
-- Idempotente.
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
   WHERE id = 'c0000001-0000-4000-8000-000000000905'
     AND deleted_at IS NULL;

  INSERT INTO salvia.question (id, form_id, form_section_id, repeater_group_id, question_type, description, required, state_options_path, "order", created_at, updated_at) VALUES
    ('c0000001-0000-4000-8000-000000000907', 'f1a2c3d4-5e6f-4a1b-8c2d-3e4f5a6b7c8d', 'a0000001-0000-4000-8000-000000000010', NULL, 'text', 'Enlace — formato de remisión a Cruz Roja (URL)', true, NULL, 7, now(), now()),
    ('c0000001-0000-4000-8000-000000000908', 'f1a2c3d4-5e6f-4a1b-8c2d-3e4f5a6b7c8d', 'a0000001-0000-4000-8000-000000000010', NULL, 'text', 'Enlace — declaración juramentada (URL)', true, NULL, 8, now(), now())
  ON CONFLICT (id) DO UPDATE SET deleted_at = NULL;

  -- "Estado del caso: Caracterizado" queda después de los dos enlaces.
  UPDATE salvia.question SET "order" = 9
   WHERE id = 'c0000001-0000-4000-8000-000000000906';
END $$;
