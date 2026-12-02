-- Registro V3 · nivel de riesgo del Tamizaje en la escala del resto del sistema.
--
-- El Tamizaje V3 guardaba su resultado solo en victim_case_form2_tzv3_risk_level.
-- El detalle del caso, las listas y los reportes leen victim_case_form2_risk_level
-- (1 Bajo, 2 Medio, 3 Alto, 4 Extremo), así que los casos de Registro V3 salían
-- «Sin evaluar». Desde este cambio SaveTamizajeBranch escribe las dos columnas;
-- esto completa los casos que ya tenían el Tamizaje guardado.
--
-- Idempotente: solo toca filas con el nivel 1-4 vacío.
UPDATE salvia.victim_case_form2 f
   SET victim_case_form2_risk_level = CASE e.victim_case_form2_enums_code
           WHEN 'ba' THEN 1 WHEN 'mo' THEN 2 WHEN 'al' THEN 3 WHEN 'ex' THEN 4 END
  FROM salvia.victim_case_form2_enums e
 WHERE e.victim_case_form2_enums_id = f.victim_case_form2_tzv3_risk_level
   AND e.victim_case_form2_enums_category = 'victim_case_form2_tzv3_risk_level'
   AND e.victim_case_form2_enums_code IN ('ba', 'mo', 'al', 'ex')
   AND (f.victim_case_form2_risk_level IS NULL OR f.victim_case_form2_risk_level = 0);
