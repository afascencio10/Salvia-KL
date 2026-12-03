-- Texto opcional y aviso de oficio en la conclusión del seguimiento V.4,
-- justo después de la acción institucional (da5c0a72-3d27-470a-ac63-74929fc8e090).
-- UUID de q:con.accionesDesc y q:con.alertaOficio. Visibles si esa respuesta es Sí.
-- Si una pregunta ya está activa, no mueve su orden. Si está borrada, la restaura.
DO $$
DECLARE
  accion_id varchar := 'da5c0a72-3d27-470a-ac63-74929fc8e090';
  texto_id varchar := '94eb1e7a-aaa1-4b29-99c7-ec60e888caa7';
  alerta_id varchar := '0446659b-9f5b-45b3-b98e-56fb62b57ae6';
  texto_label varchar := 'Describa las acciones desplegadas a partir de la conclusión del ciclo de atención:';
  alerta_label varchar := 'ALERTA: Si durante la gestión se elaboró y remitió un oficio a alguna entidad, recuerde registrar cada entidad destinataria en el apartado «Identificación de entidades».';
  sec_id varchar;
  frm_id varchar;
  base_order int;
  texto_activo boolean;
  alerta_activa boolean;
  slot int;
BEGIN
  SELECT form_id, form_section_id, "order"
    INTO frm_id, sec_id, base_order
    FROM salvia.question
   WHERE id = accion_id
     AND deleted_at IS NULL;

  IF sec_id IS NULL THEN
    RETURN;
  END IF;

  texto_activo := EXISTS (
    SELECT 1 FROM salvia.question WHERE id = texto_id AND deleted_at IS NULL
  );
  alerta_activa := EXISTS (
    SELECT 1 FROM salvia.question WHERE id = alerta_id AND deleted_at IS NULL
  );

  IF NOT texto_activo THEN
    UPDATE salvia.question
       SET "order" = "order" + 1
     WHERE form_section_id = sec_id
       AND "order" > base_order
       AND id <> texto_id
       AND id <> alerta_id
       AND deleted_at IS NULL;

    INSERT INTO salvia.question (
      id, form_id, form_section_id, repeater_group_id, question_type,
      description, required, state_options_path, "order"
    )
    SELECT texto_id, frm_id, sec_id, NULL, 'text', texto_label, false, NULL, base_order + 1
     WHERE NOT EXISTS (SELECT 1 FROM salvia.question WHERE id = texto_id);

    UPDATE salvia.question
       SET deleted_at = NULL,
           form_id = frm_id,
           form_section_id = sec_id,
           repeater_group_id = NULL,
           question_type = 'text',
           description = texto_label,
           required = false,
           state_options_path = NULL,
           "order" = base_order + 1
     WHERE id = texto_id
       AND deleted_at IS NOT NULL;

    base_order := base_order + 1;
  ELSE
    SELECT "order" INTO base_order
      FROM salvia.question
     WHERE id = texto_id
       AND deleted_at IS NULL;
  END IF;

  IF NOT alerta_activa THEN
    slot := base_order + 1;
    UPDATE salvia.question
       SET "order" = "order" + 1
     WHERE form_section_id = sec_id
       AND "order" >= slot
       AND id <> texto_id
       AND id <> alerta_id
       AND deleted_at IS NULL;

    INSERT INTO salvia.question (
      id, form_id, form_section_id, repeater_group_id, question_type,
      description, required, state_options_path, "order"
    )
    SELECT alerta_id, frm_id, sec_id, NULL, 'info', alerta_label, false, NULL, slot
     WHERE NOT EXISTS (SELECT 1 FROM salvia.question WHERE id = alerta_id);

    UPDATE salvia.question
       SET deleted_at = NULL,
           form_id = frm_id,
           form_section_id = sec_id,
           repeater_group_id = NULL,
           question_type = 'info',
           description = alerta_label,
           required = false,
           state_options_path = NULL,
           "order" = slot
     WHERE id = alerta_id
       AND deleted_at IS NOT NULL;
  END IF;

  INSERT INTO salvia.visibility_condition (
    id, target_type, target_id, trigger_question_id, trigger_state_path, trigger_value, operator
  )
  SELECT v.id, v.target_type, v.target_id, v.trigger_question_id, v.trigger_state_path, v.trigger_value, v.operator
    FROM (VALUES
      ('d7e91609-ede9-4984-afd3-db2a5b542697'::varchar, 'QUESTION', texto_id, accion_id, NULL::varchar, 'true', 'EQUALS'),
      ('e0b5ac0b-e1bd-49cf-9db6-c6f8119a3646', 'QUESTION', alerta_id, accion_id, NULL::varchar, 'true', 'EQUALS')
    ) AS v(id, target_type, target_id, trigger_question_id, trigger_state_path, trigger_value, operator)
   WHERE NOT EXISTS (
     SELECT 1 FROM salvia.visibility_condition c WHERE c.id = v.id
   );
END $$;
