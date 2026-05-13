ALTER TABLE jobs ADD COLUMN insured_name TEXT;

ALTER TABLE jobs DROP COLUMN insured_first_name;
ALTER TABLE jobs DROP COLUMN insured_last_name;
