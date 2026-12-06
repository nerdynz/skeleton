-- media's file table. path is relative to the app's FileRoot.
CREATE TABLE IF NOT EXISTS "public"."file" (
    "file_ulid" varchar(26) NOT NULL,
    "site_ulid" varchar(26) NOT NULL REFERENCES site(site_ulid),
    "filename" text NOT NULL,
    "path" text NOT NULL,
    "content_type" text NOT NULL,
    "size" bigint NOT NULL,
    "sha256" char(64) NOT NULL,
    "date_created" timestamptz NOT NULL DEFAULT now(),
    "date_modified" timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY ("file_ulid")
);
CREATE INDEX IF NOT EXISTS file_site_ulid_date_created_idx ON file (site_ulid, date_created DESC);
