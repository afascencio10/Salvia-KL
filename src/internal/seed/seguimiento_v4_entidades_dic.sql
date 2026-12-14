-- Ajustes de entidades del seguimiento V.4, diciembre 2026.
-- Mueve el seguimiento de barreras ya asociadas, renombra la conclusión,
-- agrega Descripción, iguala la gestión y hace obligatorias las listas
-- de la barrera nueva con la opción Otra. Idempotente. No borra envíos.
DO $$
DECLARE
  v4_form varchar := 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f';
  parent_rep varchar := '2d252cc8-b411-49d3-b14c-732911af43a4';
  activa_rep varchar := 'c69a3952-ac2f-4134-9343-c946be8867a5';
  info_id varchar := '66f8aee9-d5f8-43e8-b91f-1bc55223632f';
  motivo_id varchar := '90bbfc91-9c05-43d9-8245-43ade2c9818b';
  desc_id varchar := 'fb524069-aaf5-4c45-ab4b-a3b459cbab97';
  cierre_id varchar := '622b039e-6068-4d77-a1a4-a15db3d6bf1f';
  motivo_label varchar := '¿Se realiza conclusión del seguimiento de la barrera?';
  frm varchar;
  sec varchar;
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM salvia.form WHERE id = v4_form AND deleted_at IS NULL
  ) THEN
    RETURN;
  END IF;

  IF EXISTS (
    SELECT 1 FROM salvia.question
     WHERE id = info_id AND "order" = 3 AND deleted_at IS NULL
  ) THEN
    UPDATE salvia.question
       SET "order" = "order" - 1
     WHERE repeater_group_id = parent_rep
       AND "order" BETWEEN 4 AND 7
       AND deleted_at IS NULL;

    UPDATE salvia.question
       SET "order" = 7
     WHERE id = info_id
       AND deleted_at IS NULL;
  END IF;

  -- El id de la condición no es el del generador en bases ya sembradas.
  -- Se ancla por el repetidor para que las fichas queden bajo el aviso.
  UPDATE salvia.visibility_condition
     SET trigger_question_id = info_id,
         updated_at = NOW()
   WHERE target_type = 'REPEATER_GROUP'
     AND target_id = activa_rep
     AND trigger_question_id IS DISTINCT FROM info_id;

  UPDATE salvia.question
     SET description = motivo_label
   WHERE id = motivo_id
     AND deleted_at IS NULL
     AND description IS DISTINCT FROM motivo_label;

  UPDATE salvia.option
     SET deleted_at = NOW()
   WHERE id = 'f517e009-d164-4599-a6ec-869473477f84'
     AND deleted_at IS NULL;

  UPDATE salvia.option
     SET label = 'Activación de ruta interinstitucional (Generar oficio)'
   WHERE id = 'd95c73df-5e41-4bb9-ad2b-1290b499ed67'
     AND deleted_at IS NULL
     AND label IS DISTINCT FROM 'Activación de ruta interinstitucional (Generar oficio)';

  INSERT INTO salvia.option (id, question_id, label, value, "order")
  VALUES
    ('11ff6227-6006-4b60-b4a2-d82eae02f524', motivo_id, 'Barrera identificada que no requiere acciones adicionales inmediatas', 'sin_acciones', 4),
    ('ef59efd0-c925-4ea1-b572-e7f723f83e60', motivo_id, 'Barrera institucional identificada y gestionada por el equipo Salvia', 'gestionada_salvia', 5),
    ('f63d1f95-dcba-4292-9239-4ac9f7528752', 'b1c00110-0709-43f8-8dc4-a62d12e900f9', 'Gestión administrativa - Llamada', 'gestion_llamada', 3),
    ('4d9f0cd3-ba7c-4fc0-beb6-81a7c957393f', 'b1c00110-0709-43f8-8dc4-a62d12e900f9', 'Orientación y enrutamiento - Llamada', 'orientacion_llamada', 4),
    ('0c5e642c-feb9-4333-a702-84abb1371241', '303ea7ac-fefd-4395-b3f2-14dbfd3f6859', 'Otra', 'otra', 13),
    ('9b648ecf-5580-4ee1-8e27-4f8f37a1c89d', 'fee27510-4126-43fa-8241-363959d434b0', 'Otra', 'otra', 14),
    ('2ef7ff4e-90de-488c-a7ff-269df09cb704', 'ff456afb-440f-422f-898f-5ddb8dbfbec9', 'Otra', 'otra', 9),
    ('868ab51d-501f-42b4-a67b-c0b144c2d62e', '108010ba-dd7e-4236-acf4-09ea0c5a3a35', 'Otra', 'otra', 13),
    ('06787b48-7c5a-44f5-bc05-c311d3889967', 'de73b094-eca8-4653-93dc-2222e1535216', 'Otra', 'otra', 14),
    ('28ed6314-19a3-45ee-bb5d-d1793fda2014', 'd2057bc1-a0a7-49d1-8dba-316b6fd4d283', 'Otra', 'otra', 9)
  ON CONFLICT (id) DO UPDATE
     SET deleted_at = NULL,
         label = EXCLUDED.label,
         value = EXCLUDED.value,
         "order" = EXCLUDED."order";

  UPDATE salvia.question
     SET required = true
   WHERE id IN (
     '303ea7ac-fefd-4395-b3f2-14dbfd3f6859',
     'fee27510-4126-43fa-8241-363959d434b0',
     'ff456afb-440f-422f-898f-5ddb8dbfbec9',
     '108010ba-dd7e-4236-acf4-09ea0c5a3a35',
     'de73b094-eca8-4653-93dc-2222e1535216',
     'd2057bc1-a0a7-49d1-8dba-316b6fd4d283'
   )
     AND deleted_at IS NULL
     AND required IS DISTINCT FROM true;

  UPDATE salvia.visibility_condition AS vc
     SET trigger_question_id = v.trigger_id,
         trigger_value = 'otra',
         operator = 'INCLUDES',
         trigger_state_path = NULL
    FROM (VALUES
      ('344aebea-3f01-4f72-bb47-e8f653e46280', '303ea7ac-fefd-4395-b3f2-14dbfd3f6859'),
      ('9880056d-4230-400d-beb9-4d8ec24e0b2c', 'fee27510-4126-43fa-8241-363959d434b0'),
      ('264d4e2c-d9bb-4b3c-8e71-98903e944491', 'ff456afb-440f-422f-898f-5ddb8dbfbec9'),
      ('3fd6fa82-6f1c-4f6b-a628-9042bd7f64e5', '108010ba-dd7e-4236-acf4-09ea0c5a3a35'),
      ('8f468724-462b-4b5e-bd92-552d982f5b73', 'de73b094-eca8-4653-93dc-2222e1535216'),
      ('d8e6a756-bfe9-4e12-808a-3ea824401869', 'd2057bc1-a0a7-49d1-8dba-316b6fd4d283')
    ) AS v(id, trigger_id)
   WHERE vc.id = v.id
     AND (
       vc.trigger_question_id IS DISTINCT FROM v.trigger_id
       OR vc.trigger_value IS DISTINCT FROM 'otra'
       OR vc.operator IS DISTINCT FROM 'INCLUDES'
     );

  IF NOT EXISTS (
    SELECT 1 FROM salvia.question WHERE id = desc_id AND deleted_at IS NULL
  ) THEN
    SELECT q.form_id, q.form_section_id
      INTO frm, sec
      FROM salvia.question AS q
     WHERE q.id = motivo_id
       AND q.deleted_at IS NULL;

    IF sec IS NOT NULL THEN
      UPDATE salvia.question
         SET "order" = "order" + 1
       WHERE repeater_group_id = activa_rep
         AND "order" >= 4
         AND id <> desc_id
         AND deleted_at IS NULL;

      INSERT INTO salvia.question (
        id, form_id, form_section_id, repeater_group_id, question_type,
        description, required, state_options_path, "order"
      )
      SELECT desc_id, frm, sec, activa_rep, 'text', 'Descripción', false, NULL, 4
       WHERE NOT EXISTS (SELECT 1 FROM salvia.question WHERE id = desc_id);

      UPDATE salvia.question
         SET deleted_at = NULL,
             form_id = frm,
             form_section_id = sec,
             repeater_group_id = activa_rep,
             question_type = 'text',
             description = 'Descripción',
             required = false,
             state_options_path = NULL,
             "order" = 4
       WHERE id = desc_id
         AND deleted_at IS NOT NULL;
    END IF;
  END IF;

  INSERT INTO salvia.visibility_condition (
    id, target_type, target_id, trigger_question_id, trigger_state_path, trigger_value, operator
  )
  SELECT '8bf3deae-b1c4-4569-9da2-f6d25a3d1e4c', 'QUESTION', desc_id, cierre_id, NULL, 'true', 'EQUALS'
   WHERE EXISTS (SELECT 1 FROM salvia.question WHERE id = desc_id AND deleted_at IS NULL)
  ON CONFLICT (id) DO NOTHING;

  -- La debida diligencia se ve aunque el acuerdo sea No.
  DELETE FROM salvia.visibility_condition
   WHERE id IN (
     '1f884018-a525-4b27-9ed4-a030b6bf7238',
     '1faac736-1e8f-4879-b0f2-d87a5a48b667'
   );

  -- Ninguna sale de los canales de las dos secciones de entidades.
  UPDATE salvia.option
     SET deleted_at = NOW()
   WHERE id IN (
     '12cd02a9-8f4d-4ea0-8d82-f76c1fd909a4',
     '1c83be66-5aff-41ea-9847-6955823b8107'
   )
     AND deleted_at IS NULL;

  -- «Con quién» va justo después de quién brindó la información.
  IF NOT EXISTS (
    SELECT 1 FROM salvia.question
     WHERE id = 'a526eb95-a448-4c66-890f-19d6640c3480'
       AND deleted_at IS NULL
  ) THEN
    SELECT q.form_id, q.form_section_id
      INTO frm, sec
      FROM salvia.question AS q
     WHERE q.id = '86a2fa68-74e3-4e65-86bf-28dfdf2ab8c3'
       AND q.deleted_at IS NULL;

    IF sec IS NOT NULL THEN
      UPDATE salvia.question
         SET "order" = "order" + 1
       WHERE form_section_id = sec
         AND "order" >= 2
         AND id <> 'a526eb95-a448-4c66-890f-19d6640c3480'
         AND deleted_at IS NULL;

      INSERT INTO salvia.question (
        id, form_id, form_section_id, repeater_group_id, question_type,
        description, required, state_options_path, "order"
      )
      SELECT 'a526eb95-a448-4c66-890f-19d6640c3480', frm, sec, NULL, 'text',
             'Con quién', true, NULL, 2
       WHERE NOT EXISTS (
         SELECT 1 FROM salvia.question WHERE id = 'a526eb95-a448-4c66-890f-19d6640c3480'
       );

      UPDATE salvia.question
         SET deleted_at = NULL,
             form_id = frm,
             form_section_id = sec,
             repeater_group_id = NULL,
             question_type = 'text',
             description = 'Con quién',
             required = true,
             state_options_path = NULL,
             "order" = 2
       WHERE id = 'a526eb95-a448-4c66-890f-19d6640c3480'
         AND deleted_at IS NOT NULL;
    END IF;
  END IF;

  INSERT INTO salvia.visibility_condition (
    id, target_type, target_id, trigger_question_id, trigger_state_path, trigger_value, operator
  )
  SELECT 'fca1358f-4dd7-45e2-987a-632f137c7760', 'QUESTION',
         'a526eb95-a448-4c66-890f-19d6640c3480',
         '86a2fa68-74e3-4e65-86bf-28dfdf2ab8c3', NULL, 'indirecto', 'EQUALS'
   WHERE EXISTS (
     SELECT 1 FROM salvia.question
      WHERE id = 'a526eb95-a448-4c66-890f-19d6640c3480'
        AND deleted_at IS NULL
   )
  ON CONFLICT (id) DO NOTHING;

  UPDATE salvia.question
     SET description = 'Motivo de remisión'
   WHERE id = 'a186dd5e-582a-4a08-b7e7-03e996ccecbc'
     AND deleted_at IS NULL
     AND description IS DISTINCT FROM 'Motivo de remisión';

  DELETE FROM salvia.visibility_condition
   WHERE id IN (
     '4ef1c86c-8ce5-4c6f-b0f1-382a38053be1',
     '8ed8136e-1881-4796-a7a6-c55fc98d4674',
     'd3a3de4d-85bf-4ceb-afe5-fb8a5b86452a'
   );

  UPDATE salvia.question
     SET deleted_at = NOW()
   WHERE id IN (
     '6f883e62-10a3-4647-9a1d-0ce0a2884bdf',
     '6ebedc93-f632-4aa5-be1a-b828f8faadab',
     '3f4b0325-7129-412b-ae91-788a4269a458',
     '729d7638-f568-4c87-b1c1-98aec8884ef1'
   )
     AND deleted_at IS NULL;
END $$;
