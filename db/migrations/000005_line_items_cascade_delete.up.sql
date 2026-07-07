ALTER TABLE line_items
  DROP CONSTRAINT line_items_job_id_fkey,
  ADD CONSTRAINT line_items_job_id_fkey
    FOREIGN KEY (job_id) REFERENCES jobs(id) ON DELETE CASCADE;
