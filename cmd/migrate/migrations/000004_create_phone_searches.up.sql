CREATE TABLE IF NOT EXISTS phone_searches (
  id UUID PRIMARY KEY,
  phone TEXT NOT NULL,
  searcher_user_id UUID NOT NULL,
  searched_at TIMESTAMP(6) WITH TIME ZONE NOT NULL DEFAULT NOW(),
  search_type TEXT NOT NULL,
  CONSTRAINT phone_searches_unique UNIQUE (phone, searcher_user_id, searched_at)
);