-- Ajustes aprobados del prototipo de seguimiento V.4.
-- Idempotente. Si el formulario no existe, no escribe.
-- No regenera el seed histórico.
DO $$
DECLARE
  orden_acciones integer;
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM salvia.form
     WHERE id = 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f' AND deleted_at IS NULL
  ) THEN
    RETURN;
  END IF;

  UPDATE salvia.question
     SET description = 'Para que la remisión sea válida se debe marcar el criterio obligatorio y sumar mínimo 3 puntos con los otros criterios. Estado de la Remisión: '
   WHERE id = '0815b8d9-465b-47ec-8a9f-89b6a087c298'
     AND description IS DISTINCT FROM 'Para que la remisión sea válida se debe marcar el criterio obligatorio y sumar mínimo 3 puntos con los otros criterios. Estado de la Remisión: ';

  UPDATE salvia.render_modification
     SET modification_type = 'REPLACE',
         search_string = 'Remisión:'
   WHERE id = '38eb0ceb-1ec8-40aa-8fc2-95da23ede756'
     AND (modification_type IS DISTINCT FROM 'REPLACE' OR search_string IS DISTINCT FROM 'Remisión:');

  UPDATE salvia.question
     SET description = 'Se identificó un factor de riesgo extremo. Considere remitir a medidas de emergencia.'
   WHERE id = 'b16284c9-344c-4f1e-b034-f35217359b8e'
     AND description IS DISTINCT FROM 'Se identificó un factor de riesgo extremo. Considere remitir a medidas de emergencia.';

  UPDATE salvia.question
     SET description = '¿Salvia debe realizar nuevas gestiones institucionales en el marco de la debida diligencia?'
   WHERE id IN (
     '327ad533-04aa-403d-b4a2-47972db581dd',
     '7a02a2d7-701f-4fa8-84bf-a9a4c4789251'
   )
     AND description IS DISTINCT FROM '¿Salvia debe realizar nuevas gestiones institucionales en el marco de la debida diligencia?';

  UPDATE salvia.question
     SET description = 'Número de radicado, NUNC o medida de protección. Escriba tipo y número'
   WHERE id = '0d8ecdf0-4f04-48f4-8443-3c7dceccb0ea'
     AND description IS DISTINCT FROM 'Número de radicado, NUNC o medida de protección. Escriba tipo y número';

  UPDATE salvia.question
     SET description = 'Información asociada a la ruta.'
   WHERE id = '30500fbb-af56-4564-9f2f-eba10fd76751'
     AND description IS DISTINCT FROM 'Información asociada a la ruta.';

  UPDATE salvia.visibility_condition
     SET operator = 'IN', trigger_value = 'indirecto,institucion'
   WHERE id = 'fca1358f-4dd7-45e2-987a-632f137c7760'
     AND (operator IS DISTINCT FROM 'IN' OR trigger_value IS DISTINCT FROM 'indirecto,institucion');

  DELETE FROM salvia.visibility_condition
   WHERE id IN (
     '8e78cf7c-4093-45e4-af3c-9f9f87203746',
     '044112c1-9084-4833-8b50-39877be19a78',
     '7add8426-4420-46a6-a8ab-f52acf15a954',
     '68e1e33b-374c-4bc7-82d1-0e1e734f5732'
   );

  INSERT INTO salvia.visibility_condition (id, target_type, target_id, trigger_question_id, trigger_state_path, trigger_value, operator) VALUES
    ('7fb3c870-ab66-4c2a-883c-36b369907b9e', 'QUESTION', '236de1c2-c1ec-46c8-8175-59d41ae6a60f', '236de1c2-c1ec-46c8-8175-59d41ae6a60f', 'entidadesEnSeguimiento.{_entryIndex}.hasBarriers', 'true', 'NOT_EQUALS'),
    ('d1da46be-0fb8-4ccc-b0e1-1c23b4c2016d', 'QUESTION', '327ad533-04aa-403d-b4a2-47972db581dd', '327ad533-04aa-403d-b4a2-47972db581dd', 'entidadesEnSeguimiento.{_entryIndex}.hasBarriers', 'true', 'NOT_EQUALS'),
    ('ed8f4a81-2ef4-4942-8ebd-30ad3c705fff', 'QUESTION', '313c47e0-0f5c-4417-b11b-f250c33b631f', '313c47e0-0f5c-4417-b11b-f250c33b631f', 'entidadesEnSeguimiento.{_entryIndex}.hasBarriers', 'true', 'NOT_EQUALS'),
    ('80f8606e-17a1-4ad8-beed-b86261f6fcbe', 'QUESTION', '9efa4ce9-8b27-42db-933e-0606c1942b14', '9efa4ce9-8b27-42db-933e-0606c1942b14', 'entidadesEnSeguimiento.{_entryIndex}.hasBarriers', 'true', 'NOT_EQUALS')
  ON CONFLICT (id) DO UPDATE SET
    operator = EXCLUDED.operator,
    trigger_value = EXCLUDED.trigger_value,
    trigger_state_path = EXCLUDED.trigger_state_path;

  UPDATE salvia.option SET "order" = 2
   WHERE id IN ('f63d1f95-dcba-4292-9239-4ac9f7528752', 'ea1db162-6b8e-431d-b6ca-f9762493a885', '05fc6efc-52aa-42b6-b86b-5342148c98f7')
     AND "order" IS DISTINCT FROM 2;
  UPDATE salvia.option SET "order" = 3
   WHERE id IN ('d95c73df-5e41-4bb9-ad2b-1290b499ed67', '1aeb8033-1a83-44f6-b614-31bd1c9d46b7', '70934da1-ae76-47fa-9e0b-9d07aa8e11ef')
     AND "order" IS DISTINCT FROM 3;
  UPDATE salvia.option SET "order" = 4
   WHERE id IN ('069688af-2459-4eb6-ad99-b6ccd6252bdd', '4a60e96b-b66e-424d-9ca0-4e1966368438', '4d1a9498-433a-4aba-bd99-54e1208d403d')
     AND "order" IS DISTINCT FROM 4;
  UPDATE salvia.option SET "order" = 1
   WHERE id = '4d9f0cd3-ba7c-4fc0-beb6-81a7c957393f'
     AND "order" IS DISTINCT FROM 1;

  INSERT INTO salvia.option (id, question_id, label, value, "order") VALUES
    ('7df821cc-bfbe-4052-8e14-5a7d48adbafa', 'ef9272ca-7b8b-42f5-83ed-f35963879f5a', 'Orientación y enrutamiento - Llamada', 'orientacion_llamada', 1),
    ('b4915d77-01d8-40c0-b649-0e6e81dede22', 'b3310316-f2aa-4c98-a564-49377ec9c423', 'Orientación y enrutamiento - Llamada', 'orientacion_llamada', 1)
  ON CONFLICT (id) DO UPDATE SET
    label = EXCLUDED.label,
    value = EXCLUDED.value,
    "order" = EXCLUDED."order",
    deleted_at = NULL;

  SELECT "order" INTO orden_acciones
    FROM salvia.question
   WHERE id = '7c4d6706-c01f-41ba-b7cf-0f88b92063b7';
  IF orden_acciones IS NOT NULL AND orden_acciones <> 1 THEN
    UPDATE salvia.question
       SET "order" = "order" + 1
     WHERE form_section_id = 'c9d66717-fb8c-49e8-847d-4c5e1f880a2a'
       AND repeater_group_id IS NULL
       AND deleted_at IS NULL
       AND id <> '7c4d6706-c01f-41ba-b7cf-0f88b92063b7'
       AND "order" < orden_acciones;
    UPDATE salvia.question
       SET "order" = 1
     WHERE id = '7c4d6706-c01f-41ba-b7cf-0f88b92063b7';
  END IF;

  UPDATE salvia.question
     SET required = true
   WHERE id = 'a186dd5e-582a-4a08-b7e7-03e996ccecbc'
     AND required IS DISTINCT FROM true;

  INSERT INTO salvia.repeater_group (id, form_section_id, name, item_name, "order", min_repetitions, state_items, parent_repeater_group_id) VALUES
    ('9986b564-d325-4e7c-bb92-7c3aa28af0fc', 'e742200a-4bc9-4241-b552-31e4666b72b1', 'Entidades a las que se realiza activación de ruta y/o articulación interinstitucional.', 'Entidad', 7, 0, NULL, NULL)
  ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    "order" = EXCLUDED."order",
    deleted_at = NULL;

  INSERT INTO salvia.question (id, form_id, form_section_id, repeater_group_id, question_type, description, required, state_options_path, "order") VALUES
    ('708b7eb1-25a4-48ee-bfa4-49265c57e0ec', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', NULL, 'info', 'Activación de ruta realizada por Salvia', false, NULL, 4),
    ('fd4f9b2d-e16e-4406-903d-ffaf70770672', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', NULL, 'boolean', '¿La persona está de acuerdo con que SALVIA active la Ruta de Atención y las gestiones institucionales correspondientes?', true, NULL, 5),
    ('99a67d90-437b-4da8-a2e3-33c0be52fa95', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', NULL, 'boolean', '¿Salvia debe realizar nuevas gestiones institucionales en el marco de la debida diligencia?', true, NULL, 6),
    ('dc00b15f-a367-4585-8662-6131b8fce04c', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', '9986b564-d325-4e7c-bb92-7c3aa28af0fc', 'dropdown', 'Sector de la entidad', true, NULL, 1),
    ('21c6e7ff-5085-4f6a-8dab-1451cd7e35b9', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', '9986b564-d325-4e7c-bb92-7c3aa28af0fc', 'dropdown', 'Departamento', true, 'identDepartamentos', 2),
    ('32d05c77-0ee6-4934-86e6-1779722636b3', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', '9986b564-d325-4e7c-bb92-7c3aa28af0fc', 'dropdown', 'Municipio', true, 'identSugeridas.{_entryIndex}.municipios', 3),
    ('0c82a3a2-8de9-47ec-88b5-8ecd3aa18505', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', '9986b564-d325-4e7c-bb92-7c3aa28af0fc', 'dropdown', 'Vereda o zona', true, 'identSugeridas.{_entryIndex}.ciudades', 4),
    ('30a0eab2-0cdc-4118-9c2c-86b86a9c69e5', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', '9986b564-d325-4e7c-bb92-7c3aa28af0fc', 'dropdown', 'Entidad', true, 'identSugeridas.{_entryIndex}.entidades', 5),
    ('dd07da2b-7c3d-4896-b281-e399718c07ca', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', '9986b564-d325-4e7c-bb92-7c3aa28af0fc', 'text', 'Otra ¿cuál?', true, NULL, 6),
    ('520fce10-5a0e-42e6-ad76-9ad753b8e271', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', '9986b564-d325-4e7c-bb92-7c3aa28af0fc', 'text', 'Número de radicado, NUNC o medida de protección. Escriba tipo y número', true, NULL, 7),
    ('a6722569-8c14-496e-aa7c-b2f4d108868f', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', '9986b564-d325-4e7c-bb92-7c3aa28af0fc', 'date', 'Fecha en la que reportó a la entidad', true, NULL, 8),
    ('943a10ae-226b-48d9-8d69-dcaad661c658', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', '9986b564-d325-4e7c-bb92-7c3aa28af0fc', 'multiple', 'Acciones institucionales pendientes', true, 'identSugeridas.{_entryIndex}.obligaciones', 9),
    ('c5789011-484e-4ba6-859f-4a0fe52b3740', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', '9986b564-d325-4e7c-bb92-7c3aa28af0fc', 'text', 'Cuál acción pendiente', true, NULL, 10),
    ('69b0a5b0-6ac7-4883-8ba6-ab566d4c74d3', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', '9986b564-d325-4e7c-bb92-7c3aa28af0fc', 'text', 'Información asociada a la ruta.', true, NULL, 11),
    ('4e4794fa-efa4-4d77-a72d-ecb0ea4787d2', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', '9986b564-d325-4e7c-bb92-7c3aa28af0fc', 'multiple', 'Seleccione los canales utilizados para la activación o gestión de la Ruta de Atención', true, NULL, 12),
    ('4b277beb-1b4d-4a5b-b727-9122dc7f4608', 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f', 'e742200a-4bc9-4241-b552-31e4666b72b1', '9986b564-d325-4e7c-bb92-7c3aa28af0fc', 'text', '¿Qué gestiones se realizaron desde Salvia para la activación de ruta?', true, NULL, 13)
  ON CONFLICT (id) DO UPDATE SET
    description = EXCLUDED.description,
    required = EXCLUDED.required,
    "order" = EXCLUDED."order",
    state_options_path = EXCLUDED.state_options_path,
    repeater_group_id = EXCLUDED.repeater_group_id,
    deleted_at = NULL;

  INSERT INTO salvia.option (id, question_id, label, value, "order") VALUES
    ('8102d226-6d71-4a2e-8b92-e11cebb3b21c', 'dc00b15f-a367-4585-8662-6131b8fce04c', 'Salud', 'salud', 1),
    ('6f57edc3-3c32-4a62-8213-e98dd5a63bf5', 'dc00b15f-a367-4585-8662-6131b8fce04c', 'Justicia', 'justicia', 2),
    ('4ed4f854-cf99-41ea-ae60-cea687237c97', 'dc00b15f-a367-4585-8662-6131b8fce04c', 'Protección', 'proteccion', 3),
    ('49a59d29-b416-403b-8d34-27a9eba59f43', 'dc00b15f-a367-4585-8662-6131b8fce04c', 'Educación', 'educacion', 4),
    ('69a6f8c2-705b-4497-89ea-94848e785ca2', 'dc00b15f-a367-4585-8662-6131b8fce04c', 'Ministerio Público', 'ministerio', 5),
    ('3546e1b5-b242-4bb8-9b6a-b9286ea3446c', 'dc00b15f-a367-4585-8662-6131b8fce04c', 'Entidad territorial', 'territorial', 6),
    ('b603ca4c-956b-4deb-9ba7-51970c96f8de', 'dc00b15f-a367-4585-8662-6131b8fce04c', 'Organización de la sociedad civil, comunitaria o internacional de Naciones Unidas', 'osc', 7),
    ('91c93fde-50c6-4436-a856-f94286c5d974', 'dc00b15f-a367-4585-8662-6131b8fce04c', 'Entidades clave con acciones complementarias y/o especializadas frente a VBG/VPP', 'clave', 8),
    ('fa6ea7cc-57e0-419d-b7ca-7f0f9dd996f5', 'dc00b15f-a367-4585-8662-6131b8fce04c', 'Otra', 'otra', 9),
    ('7a42291c-d227-4cd5-89f2-d221033e9713', '4e4794fa-efa4-4d77-a72d-ecb0ea4787d2', 'Notificación SALVIA', 'notificacion', 1),
    ('f747dca8-be99-405a-bad6-d1e4417fa321', '4e4794fa-efa4-4d77-a72d-ecb0ea4787d2', 'Articulación institucional telefónica o por mensajería', 'articulacion', 2),
    ('838f2b0f-fc57-4b8b-8873-cdb0edf107dc', '4e4794fa-efa4-4d77-a72d-ecb0ea4787d2', 'Denuncia fácil', 'denuncia', 3),
    ('2a02c829-8197-4767-ada1-8d5ca226a0b0', '4e4794fa-efa4-4d77-a72d-ecb0ea4787d2', 'Mi Salvia', 'misalvia', 4)
  ON CONFLICT (id) DO UPDATE SET
    label = EXCLUDED.label,
    value = EXCLUDED.value,
    "order" = EXCLUDED."order",
    deleted_at = NULL;

  INSERT INTO salvia.visibility_condition (id, target_type, target_id, trigger_question_id, trigger_state_path, trigger_value, operator) VALUES
    ('24a0f53b-7ca9-4677-9d1c-e0123aaecf35', 'REPEATER_GROUP', '9986b564-d325-4e7c-bb92-7c3aa28af0fc', '99a67d90-437b-4da8-a2e3-33c0be52fa95', NULL, 'true', 'EQUALS'),
    ('b8228cbc-c708-47c6-ad10-9dcdfd21f4f5', 'QUESTION', '32d05c77-0ee6-4934-86e6-1779722636b3', '21c6e7ff-5085-4f6a-8dab-1451cd7e35b9', NULL, '__nacional__', 'NOT_EQUALS'),
    ('19e5134e-10b0-4fb1-b786-58765464fb27', 'QUESTION', '0c82a3a2-8de9-47ec-88b5-8ecd3aa18505', '21c6e7ff-5085-4f6a-8dab-1451cd7e35b9', NULL, '__nacional__', 'NOT_EQUALS'),
    ('8da4d634-9682-44b9-8904-da5ed940405f', 'QUESTION', '0c82a3a2-8de9-47ec-88b5-8ecd3aa18505', '32d05c77-0ee6-4934-86e6-1779722636b3', NULL, '__departamental__', 'NOT_EQUALS'),
    ('02e12122-a6c9-4b46-9ac7-97a39f62764a', 'QUESTION', 'dd07da2b-7c3d-4896-b281-e399718c07ca', '30a0eab2-0cdc-4118-9c2c-86b86a9c69e5', NULL, 'otra', 'EQUALS'),
    ('ac53b8c8-4e73-418e-8aa1-08c7ab9641cf', 'QUESTION', 'c5789011-484e-4ba6-859f-4a0fe52b3740', '943a10ae-226b-48d9-8d69-dcaad661c658', NULL, 'otra', 'INCLUDES')
  ON CONFLICT (id) DO UPDATE SET
    operator = EXCLUDED.operator,
    trigger_value = EXCLUDED.trigger_value,
    trigger_question_id = EXCLUDED.trigger_question_id;
END $$;
