CREATE TABLE phone_spam_scores (
  phone TEXT PRIMARY KEY,
  score FLOAT NOT NULL,
  updated_at TIMESTAMPTZ(6) NOT NULL DEFAULT now()
);