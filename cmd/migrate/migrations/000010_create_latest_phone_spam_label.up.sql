CREATE TABLE IF NOT EXISTS latest_phone_spam_label (
  phone TEXT PRIMARY KEY,
  label TEXT NOT NULL,
  note TEXT,
  moderator_id UUID NOT NULL,
  created_at TIMESTAMPTZ(6) NOT NULL DEFAULT NOW()
);