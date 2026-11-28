-- A Membership Application: a student's request to become a Member, sent to the open drive.
-- Option values (department, interests) are owned by code (internal/membership/options.go) and
-- checked there, so a list can change without a migration.
CREATE TABLE membership_applications (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  drive_id         uuid NOT NULL REFERENCES membership_drives (id) ON DELETE CASCADE,
  full_name        text NOT NULL CHECK (full_name <> ''),
  email            text NOT NULL CHECK (email <> '' AND email = lower(email)),
  phone            text NOT NULL CHECK (phone <> ''),
  whatsapp         text,
  registration_no  text NOT NULL CHECK (registration_no <> ''),       -- normalised: the 10 or 12 digits of a SUST registration number
  department       text NOT NULL,
  session_year     int  NOT NULL CHECK (session_year BETWEEN 1990 AND 2100), -- 2026 is the 2026-27 session
  blood_group      text NOT NULL CHECK (blood_group IN ('A+', 'A-', 'B+', 'B-', 'AB+', 'AB-', 'O+', 'O-')),
  interests        text[] NOT NULL DEFAULT '{}',
  other_interest   text NOT NULL DEFAULT '',
  skills           text[] NOT NULL DEFAULT '{}',
  comments         text NOT NULL DEFAULT '',
  organising_help  boolean NOT NULL DEFAULT false,
  status           text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
  rejection_reason text,
  decided_by       uuid REFERENCES accounts (id) ON DELETE SET NULL,
  decided_at       timestamptz,
  person_id        uuid REFERENCES persons (id) ON DELETE SET NULL,  -- the Person an approval made or updated
  created_at       timestamptz NOT NULL DEFAULT now(),
  CHECK ((status = 'pending') = (decided_at IS NULL))
);
-- One pending or approved application per email and per registration number in each drive.
-- Rejected ones don't count, so a prank application doesn't lock the real student out.
CREATE UNIQUE INDEX membership_applications_one_email ON membership_applications (drive_id, email)
  WHERE status IN ('pending', 'approved');
CREATE UNIQUE INDEX membership_applications_one_regno ON membership_applications (drive_id, registration_no)
  WHERE status IN ('pending', 'approved');
CREATE INDEX membership_applications_drive ON membership_applications (drive_id, created_at);
