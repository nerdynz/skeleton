-- media's image table. Matches the table scribe already has, so it's a no-op there.
CREATE TABLE IF NOT EXISTS "public"."image" (
    "image_ulid" varchar(26) NOT NULL,
    "site_ulid" varchar(26) NOT NULL REFERENCES site(site_ulid),
    "image" text,
    "original_width" numeric,
    "original_height" numeric,
    "top" numeric,
    "left" numeric,
    "scale" numeric,
    "crop_width" numeric,
    "crop_height" numeric,
    "date_created" timestamptz DEFAULT now(),
    "date_modified" timestamptz DEFAULT now(),
    "is_processed" boolean NOT NULL DEFAULT false,
    PRIMARY KEY ("image_ulid")
);
CREATE INDEX IF NOT EXISTS image_site_ulid_date_created_idx ON image (site_ulid, date_created DESC);
