CREATE INDEX IF NOT EXISTS idx_searches_phone_type_user
  ON phone_searches (phone, search_type, searcher_user_id);

CREATE INDEX IF NOT EXISTS idx_feedback_phone
  ON phone_not_spam_feedback (phone, created_at);