CREATE TABLE phone_spam_summary (
  phone TEXT PRIMARY KEY,
  reporter_count INTEGER DEFAULT 0,
  searcher_count INTEGER DEFAULT 0,
  not_spam_feedback_count INTEGER DEFAULT 0,
  first_report_time TIMESTAMP(6) WITH TIME ZONE,
  last_report_time TIMESTAMP(6) WITH TIME ZONE,
  first_search_time TIMESTAMP(6) WITH TIME ZONE,
  last_search_time TIMESTAMP(6) WITH TIME ZONE,
  updated_at TIMESTAMP(6) WITH TIME ZONE NOT NULL DEFAULT NOW()
);