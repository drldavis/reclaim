ALTER TABLE jobs
  DROP COLUMN pdf_object_key,
  DROP COLUMN pdf_generated_at;

ALTER TABLE job_reports
  ADD COLUMN filename TEXT NOT NULL DEFAULT 'job-report.pdf';

ALTER TABLE job_reports
  ALTER COLUMN filename DROP DEFAULT;
