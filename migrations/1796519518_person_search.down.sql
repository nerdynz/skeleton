-- leaves the tsv column in place, the helper used to fill it
DROP TRIGGER IF EXISTS person_insert_trigger ON person;
DROP FUNCTION IF EXISTS person_search_trigger();
