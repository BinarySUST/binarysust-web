-- A Membership Drive: the window an admin opens to take Membership Applications for one intake.
-- Past drives are kept as the record of each intake.
CREATE TABLE membership_drives (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  label      text NOT NULL CHECK (label <> ''),             -- e.g. "2026-27 intake"
  opened_at  timestamptz NOT NULL DEFAULT now(),
  closed_at  timestamptz,                                   -- NULL while open
  opened_by  uuid REFERENCES accounts (id) ON DELETE SET NULL,
  closed_by  uuid REFERENCES accounts (id) ON DELETE SET NULL,
  CHECK (closed_at IS NULL OR closed_at >= opened_at)
);
-- At most one drive is open at a time.
CREATE UNIQUE INDEX membership_drives_one_open ON membership_drives ((true)) WHERE closed_at IS NULL;
CREATE INDEX membership_drives_opened ON membership_drives (opened_at DESC);
