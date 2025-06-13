CREATE INDEX idx_phone_reports_number_created_at
  ON phone_reports (phone_number_id, created_at);

CREATE INDEX idx_phone_reports_number_suggest_name
  ON phone_reports (phone_number_id, suggest_name);
