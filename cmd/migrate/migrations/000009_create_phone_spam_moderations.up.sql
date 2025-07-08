CREATE TABLE phone_spam_moderations (
  id UUID PRIMARY KEY,
  phone TEXT NOT NULL,
  label TEXT NOT NULL,
  note TEXT,
  moderator_id UUID NOT NULL,
  created_at TIMESTAMPTZ(6) NOT NULL DEFAULT NOW()
);