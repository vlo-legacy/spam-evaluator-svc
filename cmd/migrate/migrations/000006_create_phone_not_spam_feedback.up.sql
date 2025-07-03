CREATE TABLE phone_not_spam_feedback (
  id UUID PRIMARY KEY,
  phone TEXT NOT NULL,
  reason TEXT NOT NULL,
  description TEXT,
  reporter_user_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT phone_not_spam_feedback_unique UNIQUE (phone, reporter_user_id)
);