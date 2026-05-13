ALTER TABLE jobs
  ADD COLUMN insured_first_name TEXT,
  ADD COLUMN insured_last_name  TEXT;

ALTER TABLE jobs DROP COLUMN insured_name;
