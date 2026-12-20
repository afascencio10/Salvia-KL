-- Medidas de emergencia: se quita del flujo el paso "Gestionar territorio" del Enlace
-- Territorial (en). Al aprobar las cotizaciones la remisión ahora pasa directo a
-- en_seguimiento y se crea "Marcar medidas como otorgadas" para Cruz Roja (cr).
-- El rol nuevo ot (Operador territorio medidas) solo comenta en la trazabilidad.
--
-- Este script cierra las tareas gestionar_territorio que quedaron abiertas y lleva sus
-- remisiones al mismo punto del flujo nuevo. Se aplica solo al arrancar
-- (seed.EnsureMigraciones). Idempotente: una segunda pasada no encuentra tareas abiertas.

-- 1. Marcado de otorgadas para cada remisión aprobada con gestión de territorio abierta
--    (solo si todavía no tiene uno).
INSERT INTO salvia.case_task
    (id, category, type, description, assigned_user_id, assigned_role, status,
     case_id, follow_up_id, emergency_measure_referral_id, created_at, updated_at)
SELECT gen_random_uuid(), 'Medidas de Emergencia', 'marcar_otorgadas', 'Marcar medidas como otorgadas',
       '', 'cr', 'ToDo', gt.case_id, gt.follow_up_id, gt.emergency_measure_referral_id, now(), now()
FROM salvia.case_task gt
JOIN salvia.emergency_measure_referral r
  ON r.id = gt.emergency_measure_referral_id
 AND r.status = 'aprobadas'
 AND r.deleted_at IS NULL
WHERE gt.type = 'gestionar_territorio'
  AND gt.status = 'ToDo'
  AND gt.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1 FROM salvia.case_task m
       WHERE m.emergency_measure_referral_id = gt.emergency_measure_referral_id
         AND m.type = 'marcar_otorgadas'
         AND m.deleted_at IS NULL
  );

-- 2. Esas remisiones pasan a seguimiento.
UPDATE salvia.emergency_measure_referral r
   SET status = 'en_seguimiento', updated_at = now()
 WHERE r.status = 'aprobadas'
   AND r.deleted_at IS NULL
   AND EXISTS (
       SELECT 1 FROM salvia.case_task gt
        WHERE gt.emergency_measure_referral_id = r.id
          AND gt.type = 'gestionar_territorio'
          AND gt.status = 'ToDo'
          AND gt.deleted_at IS NULL
   );

-- 3. Se cierran las tareas de gestión de territorio abiertas.
UPDATE salvia.case_task
   SET status = 'Done',
       completed_at = now(),
       updated_at = now(),
       result = 'Cerrada automáticamente: el paso "Gestionar territorio" se quitó del flujo de medidas de emergencia.'
 WHERE type = 'gestionar_territorio'
   AND status = 'ToDo'
   AND deleted_at IS NULL;
