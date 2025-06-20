CREATE TABLE IF NOT EXISTS phone_reports (
  id UUID PRIMARY KEY,
  phone_number_id UUID NOT NULL,
  annoyance_level_id UUID REFERENCES annoyance_levels(id),
  suggest_name TEXT NOT NULL,
  report_type TEXT NOT NULL,
  description TEXT,
  reporter_user_id UUID NOT NULL,
  created_at TIMESTAMP(6) WITH TIME ZONE NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) WITH TIME ZONE NOT NULL DEFAULT NOW(),
  CONSTRAINT phone_reports_unique UNIQUE (phone_number_id, reporter_user_id)
);