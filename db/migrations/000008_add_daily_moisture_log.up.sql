ALTER TABLE jobs
  ADD COLUMN water_category TEXT;

ALTER TABLE jobs
  ADD CONSTRAINT jobs_water_category_check
    CHECK (
      water_category IS NULL
      OR water_category IN ('cat_1', 'cat_2', 'cat_3', 'mold')
    );

CREATE TABLE daily_moisture_entries (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id       UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
  logged_date  DATE NOT NULL,
  readings     JSONB NOT NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  CONSTRAINT daily_moisture_entries_job_date_unique
    UNIQUE (job_id, logged_date),

  CONSTRAINT daily_moisture_entries_readings_object_check
    CHECK (jsonb_typeof(readings) = 'object')
);
