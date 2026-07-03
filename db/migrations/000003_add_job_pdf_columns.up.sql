ALTER TABLE jobs
  ADD COLUMN pdf_object_key   TEXT,
  ADD COLUMN pdf_generated_at TIMESTAMPTZ;
