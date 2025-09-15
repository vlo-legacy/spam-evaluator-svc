CREATE TABLE IF NOT EXISTS categorizer_probability (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  word TEXT NOT NULL,
  prob_ham REAL,
  prob_spam REAL,
  tf_ham REAL,
  tf_spam REAL,
  idf_ham REAL,
  idf_spam REAL,
  status TEXT NOT NULL DEFAULT 'active',
  created_at TIMESTAMPTZ(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ(6) NOT NULL DEFAULT NOW(),
  created_by UUID,
  updated_by UUID
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_categorizer_probability_word ON categorizer_probability(word);

CREATE INDEX IF NOT EXISTS idx_categorizer_probability_status ON categorizer_probability(status);

CREATE INDEX IF NOT EXISTS idx_categorizer_probability_word_status ON categorizer_probability(word, status);
