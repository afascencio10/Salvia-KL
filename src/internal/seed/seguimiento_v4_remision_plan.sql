-- Motivo de medidas, aviso de aptitud psicosocial y motivo de psicosocial
-- en Seguimiento al plan de acción del V.4.
-- UUID de q:plan.motivoMedidas, q:plan.psicoApto y q:plan.motivoPsico.
-- El aviso «Remisión:» cambia con formState.psicoRemisionState.
-- Si una pregunta ya está activa, no mueve su orden. Si está borrada, la restaura.
DO $$
DECLARE
  riesgo_id varchar := '10164e84-0e54-4ebc-80f2-8143c90820e1';
  psico_id varchar := 'a1df7e02-a0d1-45e9-a779-f1c6860dc5b4';
  medidas_id varchar := 'a186dd5e-582a-4a08-b7e7-03e996ccecbc';
  aviso_id varchar := '0815b8d9-465b-47ec-8a9f-89b6a087c298';
  motivo_id varchar := '6f883e62-10a3-4647-9a1d-0ce0a2884bdf';
  sec_id varchar;
  frm_id varchar;
  next_order int;
  faltan int;
BEGIN
  SELECT form_id, form_section_id, "order" + 1
    INTO frm_id, sec_id, next_order
    FROM salvia.question
   WHERE id = riesgo_id
     AND deleted_at IS NULL;

  IF sec_id IS NULL THEN
    RETURN;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM salvia.question WHERE id = medidas_id AND deleted_at IS NULL
  ) THEN
    UPDATE salvia.question
       SET "order" = "order" + 1
     WHERE form_section_id = sec_id
       AND "order" >= next_order
       AND id <> medidas_id
       AND id <> aviso_id
       AND id <> motivo_id
       AND deleted_at IS NULL;

    INSERT INTO salvia.question (
      id, form_id, form_section_id, repeater_group_id, question_type,
      description, required, state_options_path, "order"
    )
    SELECT medidas_id, frm_id, sec_id, NULL, 'text',
           'Motivo de remisión a medidas de emergencia',
           false, NULL, next_order
     WHERE NOT EXISTS (SELECT 1 FROM salvia.question WHERE id = medidas_id);

    UPDATE salvia.question
       SET deleted_at = NULL,
           form_id = frm_id,
           form_section_id = sec_id,
           repeater_group_id = NULL,
           question_type = 'text',
           description = 'Motivo de remisión a medidas de emergencia',
           required = false,
           state_options_path = NULL,
           "order" = next_order
     WHERE id = medidas_id
       AND deleted_at IS NOT NULL;
  END IF;

  SELECT "order" + 1
    INTO next_order
    FROM salvia.question
   WHERE id = psico_id
     AND deleted_at IS NULL;

  IF next_order IS NOT NULL THEN
    faltan := 0;
    IF NOT EXISTS (SELECT 1 FROM salvia.question WHERE id = aviso_id AND deleted_at IS NULL) THEN
      faltan := faltan + 1;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM salvia.question WHERE id = motivo_id AND deleted_at IS NULL) THEN
      faltan := faltan + 1;
    END IF;

    IF faltan > 0 THEN
      UPDATE salvia.question
         SET "order" = "order" + faltan
       WHERE form_section_id = sec_id
         AND "order" >= next_order
         AND id <> aviso_id
         AND id <> motivo_id
         AND deleted_at IS NULL;

      INSERT INTO salvia.question (
        id, form_id, form_section_id, repeater_group_id, question_type,
        description, required, state_options_path, "order"
      )
      SELECT aviso_id, frm_id, sec_id, NULL, 'info',
             'Remisión:',
             false, NULL, next_order
       WHERE NOT EXISTS (SELECT 1 FROM salvia.question WHERE id = aviso_id);

      UPDATE salvia.question
         SET deleted_at = NULL,
             form_id = frm_id,
             form_section_id = sec_id,
             repeater_group_id = NULL,
             question_type = 'info',
             description = 'Remisión:',
             required = false,
             state_options_path = NULL,
             "order" = next_order
       WHERE id = aviso_id
         AND deleted_at IS NOT NULL;

      INSERT INTO salvia.question (
        id, form_id, form_section_id, repeater_group_id, question_type,
        description, required, state_options_path, "order"
      )
      SELECT motivo_id, frm_id, sec_id, NULL, 'text',
             'Motivo de remisión a psicosocial',
             false, NULL, next_order + 1
       WHERE NOT EXISTS (SELECT 1 FROM salvia.question WHERE id = motivo_id);

      UPDATE salvia.question
         SET deleted_at = NULL,
             form_id = frm_id,
             form_section_id = sec_id,
             repeater_group_id = NULL,
             question_type = 'text',
             description = 'Motivo de remisión a psicosocial',
             required = false,
             state_options_path = NULL,
             "order" = next_order + 1
       WHERE id = motivo_id
         AND deleted_at IS NOT NULL;
    END IF;
  END IF;

  INSERT INTO salvia.visibility_condition (
    id, target_type, target_id, trigger_question_id, trigger_state_path, trigger_value, operator
  )
  SELECT v.id, v.target_type, v.target_id, v.trigger_question_id, v.trigger_state_path, v.trigger_value, v.operator
    FROM (VALUES
      ('9817386e-dda0-4ee7-b985-a1f018db37bd'::varchar, 'QUESTION', medidas_id, 'f5287d9b-1a3d-4257-b4a6-f2b222cf4c23', NULL::varchar, 'true', 'EQUALS'),
      ('4ef1c86c-8ce5-4c6f-b0f1-382a38053be1', 'QUESTION', medidas_id, 'f589cd41-b3a9-4070-879e-a6e590bcbe23', NULL::varchar, 'medidas', 'INCLUDES'),
      ('4dd58a06-5cde-407a-bbf0-a1457339fdb3', 'QUESTION', aviso_id, 'f5287d9b-1a3d-4257-b4a6-f2b222cf4c23', NULL::varchar, 'true', 'EQUALS'),
      ('2b654524-b3c3-4587-92d6-db9c733208b4', 'QUESTION', aviso_id, 'f589cd41-b3a9-4070-879e-a6e590bcbe23', NULL::varchar, 'psico', 'INCLUDES'),
      ('8ed8136e-1881-4796-a7a6-c55fc98d4674', 'QUESTION', motivo_id, 'f5287d9b-1a3d-4257-b4a6-f2b222cf4c23', NULL::varchar, 'true', 'EQUALS'),
      ('d3a3de4d-85bf-4ceb-afe5-fb8a5b86452a', 'QUESTION', motivo_id, 'f589cd41-b3a9-4070-879e-a6e590bcbe23', NULL::varchar, 'psico', 'INCLUDES')
    ) AS v(id, target_type, target_id, trigger_question_id, trigger_state_path, trigger_value, operator)
   WHERE NOT EXISTS (
     SELECT 1 FROM salvia.visibility_condition c WHERE c.id = v.id
   );

  INSERT INTO salvia.render_modification (
    id, target_type, target_id, target_field, modification_type, state_path
  )
  SELECT '38eb0ceb-1ec8-40aa-8fc2-95da23ede756', 'QUESTION', aviso_id, 'description', 'SET', 'psicoRemisionState'
   WHERE NOT EXISTS (
     SELECT 1 FROM salvia.render_modification WHERE id = '38eb0ceb-1ec8-40aa-8fc2-95da23ede756'
   );
END $$;
