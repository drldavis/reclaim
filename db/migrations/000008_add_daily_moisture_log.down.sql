DROP TABLE daily_moisture_entries;

ALTER TABLE jobs
  DROP CONSTRAINT jobs_water_category_check,
  DROP COLUMN water_category;
