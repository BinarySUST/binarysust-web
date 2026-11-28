-- Private contact details, kept like email: shown to people managers in the dashboard and never
-- published. A Membership Application copies them here when it is approved.
ALTER TABLE persons
  ADD COLUMN phone           text CHECK (phone <> ''),
  ADD COLUMN whatsapp        text CHECK (whatsapp <> ''),
  ADD COLUMN registration_no text CHECK (registration_no <> ''), -- normalised: digits and capitals only
  ADD COLUMN blood_group     text CHECK (blood_group IN ('A+', 'A-', 'B+', 'B-', 'AB+', 'AB-', 'O+', 'O-'));
