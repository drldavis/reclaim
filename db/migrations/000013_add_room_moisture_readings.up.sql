ALTER TABLE rooms
  ADD COLUMN moisture_readings JSONB NOT NULL DEFAULT '{}'::jsonb,
  ADD CONSTRAINT rooms_moisture_readings_object_check
    CHECK (jsonb_typeof(moisture_readings) = 'object');
