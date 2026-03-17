UPDATE recipes
SET
    description = ''
WHERE
    description IS NULL;

ALTER TABLE recipes
ALTER COLUMN description
SET NOT NULL;
