-- Agrega sede nacional, departamental, el texto de la acción libre
-- y el rótulo Vereda o zona. Sin borrar envíos.
-- Idempotente. Generado por scripts/gen_seguimiento_v4_seed.js. No editar a mano.
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM salvia.form
     WHERE id = 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f' AND deleted_at IS NULL
  ) THEN
    RETURN;
  END IF;

  UPDATE salvia.question
     SET state_options_path = 'identDepartamentos'
   WHERE id = '7bc62f4c-f2d9-4900-b356-0ef6751e9351';

  IF NOT EXISTS (SELECT 1 FROM salvia.question WHERE id = 'e59366c5-0f30-4c51-9603-9573209716cf') THEN
    UPDATE salvia.question
       SET "order" = "order" + 1
     WHERE repeater_group_id = '2d252cc8-b411-49d3-b14c-732911af43a4'
       AND "order" >= 2;
    INSERT INTO salvia.question (id, form_id, form_section_id, repeater_group_id, question_type, description, required, state_options_path, "order") VALUES
    ('e59366c5-0f30-4c51-9603-9573209716cf', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', '28632cfa-cdd1-4762-bc42-24e367ba5c5d', '2d252cc8-b411-49d3-b14c-732911af43a4', 'text', 'Cuál acción completada', true, NULL, 2);
  END IF;

  IF NOT EXISTS (SELECT 1 FROM salvia.question WHERE id = '276e1091-b15d-4f52-9b6a-fc1e87ca3c3b') THEN
    UPDATE salvia.question
       SET "order" = "order" + 2
     WHERE repeater_group_id = '2bda4735-3927-4634-a666-c7f97949be0a'
       AND "order" >= 10;
    UPDATE salvia.question SET "order" = 11 WHERE id = 'eae97d87-952f-4bff-a78f-cb7aac2a18eb';
    INSERT INTO salvia.question (id, form_id, form_section_id, repeater_group_id, question_type, description, required, state_options_path, "order") VALUES
    ('276e1091-b15d-4f52-9b6a-fc1e87ca3c3b', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', '2bda4735-3927-4634-a666-c7f97949be0a', 'text', 'Cuál acción completada', true, NULL, 10),
    ('57787c44-5ebb-4159-bdea-7298b30f6d54', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', '2bda4735-3927-4634-a666-c7f97949be0a', 'text', 'Cuál acción pendiente', true, NULL, 12);
  END IF;

  UPDATE salvia.question
     SET description = 'Vereda o zona'
   WHERE id = '1f5a960c-0fb6-4e6a-9afd-330b7b539630'
     AND description = 'Ciudad';

  INSERT INTO salvia.visibility_condition (id, target_type, target_id, trigger_question_id, trigger_state_path, trigger_value, operator) VALUES
    ('ad8ad5ea-9af0-4d85-ab10-038c04d8fa5c', 'QUESTION', 'e59366c5-0f30-4c51-9603-9573209716cf', 'a92070e2-e90c-4f1b-9512-75b1d5638250', NULL, 'otra', 'INCLUDES'),
    ('3582371a-8d02-4359-bb4e-c2fa4cc1d180', 'QUESTION', 'ce975302-ed4e-4451-a18f-3ca9322417f5', '7bc62f4c-f2d9-4900-b356-0ef6751e9351', NULL, '__nacional__', 'NOT_EQUALS'),
    ('27f7d159-10d0-41c3-ba56-e3873a12258e', 'QUESTION', '1f5a960c-0fb6-4e6a-9afd-330b7b539630', '7bc62f4c-f2d9-4900-b356-0ef6751e9351', NULL, '__nacional__', 'NOT_EQUALS'),
    ('c824cbae-0191-4994-8a6e-5b341fdc65a2', 'QUESTION', '1f5a960c-0fb6-4e6a-9afd-330b7b539630', 'ce975302-ed4e-4451-a18f-3ca9322417f5', NULL, '__departamental__', 'NOT_EQUALS'),
    ('dc01a1a2-ea71-4d42-a0fc-e243d13e68ec', 'QUESTION', '276e1091-b15d-4f52-9b6a-fc1e87ca3c3b', 'b15d3d4f-5f5e-4eb6-8c19-f8c766e04ce0', NULL, 'otra', 'INCLUDES'),
    ('b5d177e7-3e40-4e05-9f97-bc5ed5b233e2', 'QUESTION', '57787c44-5ebb-4159-bdea-7298b30f6d54', 'eae97d87-952f-4bff-a78f-cb7aac2a18eb', NULL, 'otra', 'INCLUDES')
  ON CONFLICT (id) DO NOTHING;
END $$;
