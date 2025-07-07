CREATE INDEX IF NOT EXISTS idx_call_volume_daily_caller_phone
  ON call_volume_daily (caller_phone);

CREATE INDEX IF NOT EXISTS idx_phone_not_spam_feedback_phone
  ON phone_not_spam_feedback (phone, created_at);