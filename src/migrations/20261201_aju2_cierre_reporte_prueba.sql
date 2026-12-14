-- AJU-2 · Gestión de reportes, validación previa: motivo «Cierre por reporte de prueba».
--
-- Cierra como Inválido los reportes con datos ficticios, números de prueba o registros hechos
-- para verificación técnica, para que no cuenten como reportes válidos.
-- El backend acepta close_reason = 'rp' (victim_contacts_management_service.go) y lo resuelve
-- contra esta fila de salvia.victim_case_form2_enums (categoría victim_contact_close_reason).
--
-- Se aplica sola al arrancar la app (seed.EnsureMigraciones, registro en salvia.data_load),
-- en develop y en producción. Idempotente: no inserta si ya existe la fila
-- (por nombre o por categoría + código).

-- Alinea la secuencia por si la tabla se cargó con ids explícitos (seed_reference_enums.sql).
DO $$
DECLARE
    seq text := pg_get_serial_sequence('salvia.victim_case_form2_enums', 'victim_case_form2_enums_id');
    mx  integer;
BEGIN
    IF seq IS NOT NULL THEN
        SELECT MAX(victim_case_form2_enums_id) INTO mx FROM salvia.victim_case_form2_enums;
        IF mx IS NOT NULL THEN
            EXECUTE format('SELECT setval(%L, GREATEST(%s, (SELECT last_value FROM %s)))', seq, mx, seq);
        END IF;
    END IF;
END $$;

INSERT INTO salvia.victim_case_form2_enums
    (victim_case_form2_enums_i_code, victim_case_form2_enums_name,
     victim_case_form2_enums_code,   victim_case_form2_enums_category)
SELECT gen_random_uuid()::text, 'victim_contact_close_reason_reporte_prueba', 'rp', 'victim_contact_close_reason'
WHERE NOT EXISTS (
    SELECT 1 FROM salvia.victim_case_form2_enums e
    WHERE e.victim_case_form2_enums_name = 'victim_contact_close_reason_reporte_prueba'
       OR (e.victim_case_form2_enums_category = 'victim_contact_close_reason' AND e.victim_case_form2_enums_code = 'rp')
);
