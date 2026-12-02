-- Oculta «¿A qué institución acudió?» de la barrera nueva en Identificación
-- y en Seguimiento. La sede queda en barrier_v2.entity_branch_id.
-- Las respuestas ya guardadas no se borran.
UPDATE salvia.question
   SET deleted_at = NOW()
 WHERE id IN (
   '41d098f8-4944-4ea0-a298-263e2e747aa3',
   'a9ba47c7-94ba-4d36-ac5a-1510276ad861',
   '0c531625-e6ec-4669-97d5-afd1cf349758',
   '19531c57-621e-4b79-b6de-c5f25fab0194',
   '82e975bc-fcc5-497d-b145-305c330e5450',
   '2cc4e647-1405-4007-84ce-ad88792c7418'
 )
   AND deleted_at IS NULL;
