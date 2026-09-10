ALTER TABLE rooms
  DROP CONSTRAINT rooms_moisture_readings_object_check,
  DROP COLUMN moisture_readings;
