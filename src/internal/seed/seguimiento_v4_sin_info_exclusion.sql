-- Quita el aviso «Remitió a medidas de emergencia…» del seguimiento V.4.
-- No borra envíos ni el resto del formulario. Idempotente.
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM salvia.form
     WHERE id = 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f' AND deleted_at IS NULL
  ) THEN
    RETURN;
  END IF;

  UPDATE salvia.question
     SET deleted_at = now()
   WHERE id = '9678bc5f-c9a2-4efd-8c9b-7d816a6c2047'
     AND deleted_at IS NULL;

  DELETE FROM salvia.visibility_condition
   WHERE id IN (
     '13c62f08-2652-48d0-903e-dcd6d22b8584',
     'c852de28-2d57-4ddf-9dcb-0ef54a30ec2b'
   );
END $$;
