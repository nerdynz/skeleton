-- person's tsv was built in PersonHelper.save, now the database keeps it up to date so every write
-- path (and regenerating the helper) is covered. Same weights as before. Safe to rerun.
ALTER TABLE "person" ADD COLUMN IF NOT EXISTS "tsv" tsvector;

CREATE OR REPLACE FUNCTION person_search_trigger() RETURNS trigger AS $$
BEGIN
  NEW.tsv :=
    setweight(to_tsvector('simple', coalesce(NEW."name", '')), 'A') ||
    setweight(to_tsvector('simple', coalesce(NEW."username"::text, '')), 'B') ||
    setweight(to_tsvector('simple', coalesce(NEW."email"::text, '')), 'B') ||
    setweight(to_tsvector('simple', coalesce(NEW."phone", '')), 'C');
  RETURN NEW;
END
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS person_insert_trigger ON person;
CREATE TRIGGER person_insert_trigger BEFORE INSERT OR UPDATE ON person
  FOR EACH ROW EXECUTE PROCEDURE person_search_trigger();

CREATE INDEX IF NOT EXISTS person_tsv_idx ON person USING gin (tsv);
UPDATE person SET tsv = tsv; -- backfill existing rows
