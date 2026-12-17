-- Aviso de medidas de emergencia tras un factor extremo, ocultar la ubicación
-- de la barrera nueva y agregar Gestión administrativa - Llamada.
-- Los UUID son los de seguimientoV4ID. Si el aviso ya está activo, no mueve el orden.
DO $$
DECLARE
  extremos_id varchar := '3886b772-0141-48d1-ae72-b0ec8e57f007';
  aviso_id varchar := 'b16284c9-344c-4f1e-b034-f35217359b8e';
  sec_id varchar;
  frm_id varchar;
  next_order int;
BEGIN
  UPDATE salvia.question
     SET deleted_at = NOW()
   WHERE id IN (
     'b0a00008-defe-49f0-892b-cf67e337bafd',
     '17bbe2a5-257f-4d88-8500-a54758414494',
     '598a375a-bea5-4d81-b2b0-1a605ba0e5c0',
     'df74f0d3-1685-4fde-9d42-57e997b12bef',
     '4ecd6ef7-81ae-4854-bac6-230637437813',
     'fe716a4e-b804-44ee-846b-7eb91fe8fb64'
   )
     AND deleted_at IS NULL;

  INSERT INTO salvia.option (id, question_id, label, value, "order")
  SELECT v.id, v.question_id, v.label, v.value, v.ord
    FROM (VALUES
      ('05fc6efc-52aa-42b6-b86b-5342148c98f7'::varchar, 'b3310316-f2aa-4c98-a564-49377ec9c423', 'Gestión administrativa - Llamada', 'gestion_llamada', 3),
      ('ea1db162-6b8e-431d-b6ca-f9762493a885', 'ef9272ca-7b8b-42f5-83ed-f35963879f5a', 'Gestión administrativa - Llamada', 'gestion_llamada', 3)
    ) AS v(id, question_id, label, value, ord)
   WHERE EXISTS (SELECT 1 FROM salvia.question q WHERE q.id = v.question_id AND q.deleted_at IS NULL)
     AND NOT EXISTS (SELECT 1 FROM salvia.option o WHERE o.id = v.id);

  SELECT form_id, form_section_id, "order" + 1
    INTO frm_id, sec_id, next_order
    FROM salvia.question
   WHERE id = extremos_id
     AND deleted_at IS NULL;

  IF sec_id IS NULL THEN
    RETURN;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM salvia.question WHERE id = aviso_id AND deleted_at IS NULL
  ) THEN
    UPDATE salvia.question
       SET "order" = "order" + 1
     WHERE form_section_id = sec_id
       AND "order" >= next_order
       AND id <> aviso_id
       AND deleted_at IS NULL;

    INSERT INTO salvia.question (
      id, form_id, form_section_id, repeater_group_id, question_type,
      description, required, state_options_path, "order"
    )
    SELECT aviso_id, frm_id, sec_id, NULL, 'info',
           'Se identificó un factor de riesgo extremo. Considere remitir a medidas de emergencia.',
           false, NULL, next_order
     WHERE NOT EXISTS (SELECT 1 FROM salvia.question WHERE id = aviso_id);

    UPDATE salvia.question
       SET deleted_at = NULL,
           form_id = frm_id,
           form_section_id = sec_id,
           repeater_group_id = NULL,
           question_type = 'info',
           description = 'Se identificó un factor de riesgo extremo. Considere remitir a medidas de emergencia.',
           required = false,
           state_options_path = NULL,
           "order" = next_order
     WHERE id = aviso_id
       AND deleted_at IS NOT NULL;
  END IF;

  INSERT INTO salvia.visibility_condition (
    id, target_type, target_id, trigger_question_id, trigger_state_path, trigger_value, operator
  )
  SELECT '976f973d-1b27-45b9-b51b-1341c3228bfa', 'QUESTION', aviso_id,
         '86a2fa68-74e3-4e65-86bf-28dfdf2ab8c3', 'sugerirMedidas', 'true', 'EQUALS'
   WHERE NOT EXISTS (
     SELECT 1 FROM salvia.visibility_condition WHERE id = '976f973d-1b27-45b9-b51b-1341c3228bfa'
   );
END $$;
