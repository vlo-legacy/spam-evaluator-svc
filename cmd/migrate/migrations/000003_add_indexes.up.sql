CREATE INDEX idx_phone_reports_number_created_at
  ON phone_reports (phone, created_at);

CREATE INDEX idx_phone_reports_number_suggest_name
  ON phone_reports (phone, suggest_name);
