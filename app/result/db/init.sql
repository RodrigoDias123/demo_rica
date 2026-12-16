-- Same table the worker service creates. The worker uses IF NOT EXISTS too,
-- so both can run against the same database.
CREATE TABLE IF NOT EXISTS votes (
  id VARCHAR(255) NOT NULL UNIQUE,
  vote VARCHAR(255) NOT NULL
);

-- Sample votes so the page shows results without the vote and worker
-- services: 3 for option a, 2 for option b (60% / 40%, "5 votes").
INSERT INTO votes (id, vote) VALUES
  ('sample-voter-1', 'a'),
  ('sample-voter-2', 'a'),
  ('sample-voter-3', 'a'),
  ('sample-voter-4', 'b'),
  ('sample-voter-5', 'b')
ON CONFLICT (id) DO NOTHING;
