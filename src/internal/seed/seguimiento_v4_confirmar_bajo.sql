-- Aviso y confirmación de reasignación a riesgo bajo en el seguimiento V.4,
-- justo después de los factores extremos (3886b772-0141-48d1-ae72-b0ec8e57f007).
-- UUID de q:risk.confirmarBajoAviso y q:risk.confirmarBajo, los mismos que
-- seguimientoV4ID. Visibles cuando formState.canReassignLow es true.
-- Si la confirmación ya está activa, no mueve el orden. Si está borrada, la restaura.
DO $$
DECLARE
  extremos_id varchar := '3886b772-0141-48d1-ae72-b0ec8e57f007';
  aviso_id varchar := 'c111a59d-561e-47e5-aff8-5600edd1f1ca';
  q_id varchar := '0a3f89a7-93af-490f-a5bf-5d9d6d1adbcd';
  sec_id varchar;
  frm_id varchar;
  next_order int;
BEGIN
  SELECT form_id, form_section_id, "order" + 1
    INTO frm_id, sec_id, next_order
    FROM salvia.question
   WHERE id = extremos_id
     AND deleted_at IS NULL;

  IF sec_id IS NULL THEN
    RETURN;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM salvia.question WHERE id = q_id AND deleted_at IS NULL
  ) THEN
    UPDATE salvia.question
       SET "order" = "order" + 2
     WHERE form_section_id = sec_id
       AND "order" >= next_order
       AND id <> aviso_id
       AND id <> q_id
       AND deleted_at IS NULL;

    INSERT INTO salvia.question (
      id, form_id, form_section_id, repeater_group_id, question_type,
      description, required, state_options_path, "order"
    )
    SELECT aviso_id, frm_id, sec_id, NULL, 'info',
           'El caso califica para reasignación al equipo de Riesgo Bajo. Confirma para continuar.',
           false, NULL, next_order
     WHERE NOT EXISTS (SELECT 1 FROM salvia.question WHERE id = aviso_id);

    INSERT INTO salvia.question (
      id, form_id, form_section_id, repeater_group_id, question_type,
      description, required, state_options_path, "order"
    )
    SELECT q_id, frm_id, sec_id, NULL, 'boolean',
           '¿Confirmar reasignación del caso a riesgo bajo?',
           true, NULL, next_order + 1
     WHERE NOT EXISTS (SELECT 1 FROM salvia.question WHERE id = q_id);

    UPDATE salvia.question
       SET deleted_at = NULL,
           form_id = frm_id,
           form_section_id = sec_id,
           repeater_group_id = NULL,
           question_type = 'info',
           description = 'El caso califica para reasignación al equipo de Riesgo Bajo. Confirma para continuar.',
           required = false,
           state_options_path = NULL,
           "order" = next_order
     WHERE id = aviso_id
       AND deleted_at IS NOT NULL;

    UPDATE salvia.question
       SET deleted_at = NULL,
           form_id = frm_id,
           form_section_id = sec_id,
           repeater_group_id = NULL,
           question_type = 'boolean',
           description = '¿Confirmar reasignación del caso a riesgo bajo?',
           required = true,
           state_options_path = NULL,
           "order" = next_order + 1
     WHERE id = q_id
       AND deleted_at IS NOT NULL;
  END IF;

  INSERT INTO salvia.visibility_condition (
    id, target_type, target_id, trigger_question_id, trigger_state_path, trigger_value, operator
  )
  SELECT v.id, v.target_type, v.target_id, v.trigger_question_id, v.trigger_state_path, v.trigger_value, v.operator
    FROM (VALUES
      ('c5043a07-f87d-44a1-a592-f77f22b9516c'::varchar, 'QUESTION', aviso_id, '86a2fa68-74e3-4e65-86bf-28dfdf2ab8c3', 'canReassignLow'::varchar, 'true', 'EQUALS'),
      ('25e9d6ca-a6a0-441d-bb5c-85aeba71acac', 'QUESTION', q_id, '86a2fa68-74e3-4e65-86bf-28dfdf2ab8c3', 'canReassignLow', 'true', 'EQUALS')
    ) AS v(id, target_type, target_id, trigger_question_id, trigger_state_path, trigger_value, operator)
   WHERE NOT EXISTS (
     SELECT 1 FROM salvia.visibility_condition c WHERE c.id = v.id
   );
END $$;
