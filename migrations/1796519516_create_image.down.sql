-- deliberately a no-op: the image table is shared with scribe (same database), so rolling
-- skeleton back mustn't drop scribe's images
SELECT 1;
