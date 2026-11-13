-- Las fichas de Seguimiento a entidades leen entidadesEnSeguimiento
-- (solo las marcadas). El selector sigue en currentEntities.
-- Idempotente. No borra envíos.
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM salvia.form
     WHERE id = 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f' AND deleted_at IS NULL
  ) THEN
    RETURN;
  END IF;

  UPDATE salvia.repeater_group
     SET state_items = 'entidadesEnSeguimiento'
   WHERE id = '2d252cc8-b411-49d3-b14c-732911af43a4'
     AND state_items = 'currentEntities';

  UPDATE salvia.repeater_group
     SET state_items = 'entidadesEnSeguimiento.{_entryIndex}.barreras'
   WHERE id = 'c69a3952-ac2f-4134-9343-c946be8867a5'
     AND state_items = 'currentEntities.{_entryIndex}.barreras';

  UPDATE salvia.question
     SET state_options_path = 'entidadesEnSeguimiento.{_entryIndex}.obligaciones'
   WHERE id IN (
     'a92070e2-e90c-4f1b-9512-75b1d5638250',
     'ef11ca49-d15b-452d-933f-53a0ee0b4851'
   )
     AND state_options_path = 'currentEntities.{_entryIndex}.obligaciones';

  UPDATE salvia.visibility_condition
     SET trigger_state_path = 'entidadesEnSeguimiento.{_entryIndex}.hasBarriers'
   WHERE id IN (
     '99f4e104-c815-4502-a8df-d7274cf992e7',
     'cd282243-4a2b-4a2e-aa2f-eb24d0f32669'
   )
     AND trigger_state_path = 'currentEntities.{_entryIndex}.hasBarriers';
END $$;
