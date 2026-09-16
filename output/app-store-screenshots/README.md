# Reclaim App Store screenshots

This directory contains App Store-ready iPhone screenshots captured from the
local Reclaim development app with fictional demo data. The status bar is
normalized to 9:41 with full battery and signal.

## Upload set

Use the six JPEG files in `iphone-6.9-upload/`, in filename order. Each image is
1320 x 2868 pixels, has no alpha channel, and matches Apple's accepted 6.9-inch
iPhone screenshot dimensions.

`reclaim-app-store-iphone-6.9.zip` contains that same upload set at the archive
root for convenient submission.

1. Jobs dashboard
2. Job overview
3. Kitchen scope and documentation
4. Moisture drying trend
5. Daily humidity trend
6. Generated job report

The lossless simulator captures are retained in `iphone-6.9/`. The more tightly
cropped photo documentation variant is in `optional/`.

## Seeded demo

The local development database includes a fictional Summit Restoration account,
four jobs, and a featured CAT 2 water-loss job for Laura Bennett. The featured
job has five rooms, detailed room and job-level scope, three days of moisture and
humidity readings, three documentation photos, and a generated job report.

The `source-photos/` files are AI-generated fictional job-site images used only
inside the seeded demo job. They contain no real customer information.

Final source-photo prompt set:

- A photorealistic, portrait iPhone documentation photo of a bright residential
  kitchen under professional water mitigation, with removed toe-kicks,
  protective flooring, an air mover, and a dehumidifier; no people, logos, or
  readable text.
- A photorealistic, portrait close-up of a gloved technician holding a moisture
  meter against an exposed kitchen wall stud after controlled demolition; no
  faces, logos, or readable text.
- A photorealistic, portrait iPhone documentation photo of a tidy laundry room
  under professional drying, with lower drywall removed, protective flooring,
  and an air mover; no people, logos, or readable text.
