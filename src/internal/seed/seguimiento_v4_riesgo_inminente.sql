-- Pregunta de riesgo inminente en el seguimiento V.4, justo después de
-- «Medidas de emergencia a las que remite» (9780c1ae-326b-435e-be2b-e3cdd51dfe93).
-- UUID de q:plan.riesgoInminente, el mismo que seguimientoV4ID en form_service_v4.go.
-- Visible si hay remisión a equipos y Equipos incluye medidas.
-- Si la fila existe y está borrada, la restaura en ese lugar. No mueve una pregunta activa.
DO $$
DECLARE
  medidas_id varchar := '9780c1ae-326b-435e-be2b-e3cdd51dfe93';
  q_id varchar := '10164e84-0e54-4ebc-80f2-8143c90820e1';
  sec_id varchar;
  frm_id varchar;
  next_order int;
  borrada boolean;
BEGIN
  SELECT form_id, form_section_id, "order" + 1
    INTO frm_id, sec_id, next_order
    FROM salvia.question
   WHERE id = medidas_id
     AND deleted_at IS NULL;

  IF sec_id IS NULL THEN
    RETURN;
  END IF;

  SELECT (deleted_at IS NOT NULL)
    INTO borrada
    FROM salvia.question
   WHERE id = q_id;

  IF NOT FOUND THEN
    UPDATE salvia.question
       SET "order" = "order" + 1
     WHERE form_section_id = sec_id
       AND "order" >= next_order
       AND deleted_at IS NULL;

    INSERT INTO salvia.question (
      id, form_id, form_section_id, repeater_group_id, question_type,
      description, required, state_options_path, "order"
    ) VALUES (
      q_id,
      frm_id,
      sec_id,
      NULL,
      'boolean',
      '¿La remisión a medidas de emergencia es de riesgo inminente?',
      true,
      NULL,
      next_order
    );
  ELSIF borrada THEN
    UPDATE salvia.question
       SET "order" = "order" + 1
     WHERE form_section_id = sec_id
       AND "order" >= next_order
       AND id <> q_id
       AND deleted_at IS NULL;

    UPDATE salvia.question
       SET deleted_at = NULL,
           form_id = frm_id,
           form_section_id = sec_id,
           repeater_group_id = NULL,
           question_type = 'boolean',
           description = '¿La remisión a medidas de emergencia es de riesgo inminente?',
           required = true,
           state_options_path = NULL,
           "order" = next_order
     WHERE id = q_id;
  END IF;

  INSERT INTO salvia.visibility_condition (
    id, target_type, target_id, trigger_question_id, trigger_state_path, trigger_value, operator
  )
  SELECT v.id, v.target_type, v.target_id, v.trigger_question_id, v.trigger_state_path, v.trigger_value, v.operator
    FROM (VALUES
      ('9924a3a8-8e66-4ec6-bfca-328cb24ce7bb'::varchar, 'QUESTION', q_id, 'f5287d9b-1a3d-4257-b4a6-f2b222cf4c23', NULL::varchar, 'true', 'EQUALS'),
      ('bac0709a-4c70-40f9-b91f-cae1ffe20a5e', 'QUESTION', q_id, 'f589cd41-b3a9-4070-879e-a6e590bcbe23', NULL::varchar, 'medidas', 'INCLUDES')
    ) AS v(id, target_type, target_id, trigger_question_id, trigger_state_path, trigger_value, operator)
   WHERE NOT EXISTS (
     SELECT 1 FROM salvia.visibility_condition c WHERE c.id = v.id
   );
END $$;
