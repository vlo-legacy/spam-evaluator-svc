-- 1. Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 2. Create annoyance_levels table
CREATE TABLE IF NOT EXISTS annoyance_levels (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  code TEXT UNIQUE NOT NULL,
  label_vi TEXT NOT NULL,
  severity INTEGER NOT NULL CHECK (severity > 0)
);

-- 3. Insert predefined annoyance levels
INSERT INTO annoyance_levels (code, label_vi, severity) VALUES
  ('not_desired', 'Không mong muốn', 1),
  ('tired', 'Mệt mỏi', 2),
  ('annoying', 'Phiền phức', 3),
  ('extremely_upset', 'Khó chịu vô cùng', 4)
ON CONFLICT (code) DO NOTHING;