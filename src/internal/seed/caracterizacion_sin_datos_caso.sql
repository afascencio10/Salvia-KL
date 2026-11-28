-- Quita de la sección I de la Entrevista de Caracterización las preguntas que ya
-- están en el caso: identificación (I.1-I.6), perfil sociodemográfico (I.17-I.30)
-- y hechos victimizantes (I.35). El modal las muestra en "Contexto del caso".
-- Borrado lógico: las respuestas ya guardadas (salvia.answer) no se tocan.
-- No borra envíos ni el resto del formulario. Idempotente.
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM salvia.form
     WHERE id = 'f1a2c3d4-5e6f-4a1b-8c2d-3e4f5a6b7c8d' AND deleted_at IS NULL
  ) THEN
    RETURN;
  END IF;

  UPDATE salvia.question
     SET deleted_at = now()
   WHERE form_id = 'f1a2c3d4-5e6f-4a1b-8c2d-3e4f5a6b7c8d'
     AND deleted_at IS NULL
     AND id IN (
       -- Identificación
       'c0000001-0000-4000-8000-000000000101', -- nombres
       'c0000001-0000-4000-8000-000000000102', -- apellidos
       'c0000001-0000-4000-8000-000000000103', -- nombre identitario
       'c0000001-0000-4000-8000-000000000104', -- tipo de documento
       'c0000001-0000-4000-8000-000000000105', -- fecha de nacimiento
       'c0000001-0000-4000-8000-000000000106', -- edad
       -- Perfil sociodemográfico
       'c0000001-0000-4000-8000-000000000117', -- estado civil
       'c0000001-0000-4000-8000-000000000118', -- sexo
       'c0000001-0000-4000-8000-000000000119', -- identidad de género
       'c0000001-0000-4000-8000-000000000120', -- orientación sexual
       'c0000001-0000-4000-8000-00000000012a', -- orientación sexual: otra
       'c0000001-0000-4000-8000-000000000121', -- pertenencia étnica
       'c0000001-0000-4000-8000-000000000122', -- pueblo indígena
       'c0000001-0000-4000-8000-00000000012b', -- cuál pueblo indígena
       'c0000001-0000-4000-8000-000000000123', -- población migrante
       'c0000001-0000-4000-8000-000000000124', -- situación migratoria
       'c0000001-0000-4000-8000-000000000125', -- nivel educativo
       'c0000001-0000-4000-8000-000000000126', -- población especial
       'c0000001-0000-4000-8000-000000000127', -- discapacidad
       'c0000001-0000-4000-8000-000000000128', -- ajuste razonable
       -- Hechos victimizantes
       'c0000001-0000-4000-8000-000000000131'
     );

  -- Condiciones entre preguntas quitadas (orientación "otra", pueblo indígena,
  -- situación migratoria).
  DELETE FROM salvia.visibility_condition
   WHERE id IN (
     'e0000001-0000-4000-8000-000000000002',
     'e0000001-0000-4000-8000-000000000003',
     'e0000001-0000-4000-8000-000000000005'
   );
END $$;
