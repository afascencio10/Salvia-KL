-- Renombra la pregunta de factores protectores del seguimiento V.4.
-- El id es q:risk.protectores. Si el texto ya es el nuevo, no cambia nada.
UPDATE salvia.question
   SET description = 'Indique los factores protectores que se presentan en el caso'
 WHERE id = '44b5dfcf-6006-4bfc-8014-1a273167ca49'
   AND deleted_at IS NULL
   AND description IS DISTINCT FROM 'Indique los factores protectores que se presentan en el caso';
