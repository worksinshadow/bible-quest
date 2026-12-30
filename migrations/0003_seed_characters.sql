-- 0003_seed_characters.sql
-- Seeds the Bible character guide roster and the per-difficulty pools.

INSERT INTO characters (key, name, role, verse, position)
SELECT 'jesus', 'Jesus', 'The Savior', 'John 3:16', 0
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'jesus');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'abraham', 'Abraham', 'Father of faith', 'Genesis 15:6', 1
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'abraham');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'moses', 'Moses', 'The lawgiver', 'Exodus 3:10', 2
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'moses');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'david', 'David', 'The shepherd king', 'Psalm 23:1', 3
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'david');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'peter', 'Peter', 'The rock', '1 Peter 5:7', 4
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'peter');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'paul', 'Paul', 'The missionary', 'Philippians 4:13', 5
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'paul');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'mary', 'Mary', 'The mother', 'Luke 1:46', 6
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'mary');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'daniel', 'Daniel', 'The faithful one', 'Daniel 6:23', 7
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'daniel');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'esther', 'Esther', 'The brave queen', 'Esther 4:14', 8
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'esther');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'ruth', 'Ruth', 'The loyal gleaner', 'Ruth 1:16', 9
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'ruth');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'john-baptist', 'John the Baptist', 'The voice in the wilderness', 'Mark 1:6', 10
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'john-baptist');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'matthew', 'Matthew', 'The gospel writer', 'Matthew 9:9', 11
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'matthew');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'solomon', 'Solomon', 'The wise king', '1 Kings 3:12', 12
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'solomon');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'noah', 'Noah', 'The ark builder', 'Genesis 6:22', 13
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'noah');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'joseph', 'Joseph', 'The faithful dreamer', 'Genesis 45:5', 14
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'joseph');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'jonah', 'Jonah', 'The reluctant prophet', 'Jonah 2:9', 15
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'jonah');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'elijah', 'Elijah', 'The fiery prophet', '1 Kings 18:37', 16
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'elijah');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'deborah', 'Deborah', 'The judge and prophetess', 'Judges 4:4', 17
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'deborah');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'samuel', 'Samuel', 'The listening prophet', '1 Samuel 3:10', 18
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'samuel');

INSERT INTO characters (key, name, role, verse, position)
SELECT 'mary-magdalene', 'Mary Magdalene', 'The first witness', 'John 20:18', 19
WHERE NOT EXISTS (SELECT 1 FROM characters WHERE key = 'mary-magdalene');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'easy', 'jesus', 0
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'easy' AND character_key = 'jesus');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'easy', 'abraham', 1
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'easy' AND character_key = 'abraham');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'easy', 'moses', 2
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'easy' AND character_key = 'moses');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'easy', 'david', 3
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'easy' AND character_key = 'david');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'easy', 'mary', 4
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'easy' AND character_key = 'mary');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'easy', 'daniel', 5
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'easy' AND character_key = 'daniel');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'easy', 'esther', 6
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'easy' AND character_key = 'esther');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'easy', 'ruth', 7
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'easy' AND character_key = 'ruth');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'easy', 'noah', 8
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'easy' AND character_key = 'noah');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'easy', 'joseph', 9
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'easy' AND character_key = 'joseph');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'easy', 'solomon', 10
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'easy' AND character_key = 'solomon');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'easy', 'matthew', 11
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'easy' AND character_key = 'matthew');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'medium', 'moses', 0
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'medium' AND character_key = 'moses');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'medium', 'david', 1
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'medium' AND character_key = 'david');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'medium', 'peter', 2
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'medium' AND character_key = 'peter');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'medium', 'paul', 3
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'medium' AND character_key = 'paul');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'medium', 'mary', 4
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'medium' AND character_key = 'mary');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'medium', 'daniel', 5
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'medium' AND character_key = 'daniel');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'medium', 'esther', 6
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'medium' AND character_key = 'esther');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'medium', 'ruth', 7
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'medium' AND character_key = 'ruth');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'medium', 'john-baptist', 8
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'medium' AND character_key = 'john-baptist');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'medium', 'matthew', 9
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'medium' AND character_key = 'matthew');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'medium', 'solomon', 10
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'medium' AND character_key = 'solomon');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'medium', 'jonah', 11
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'medium' AND character_key = 'jonah');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'medium', 'deborah', 12
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'medium' AND character_key = 'deborah');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'medium', 'samuel', 13
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'medium' AND character_key = 'samuel');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'hard', 'peter', 0
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'hard' AND character_key = 'peter');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'hard', 'paul', 1
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'hard' AND character_key = 'paul');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'hard', 'daniel', 2
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'hard' AND character_key = 'daniel');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'hard', 'jesus', 3
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'hard' AND character_key = 'jesus');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'hard', 'moses', 4
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'hard' AND character_key = 'moses');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'hard', 'abraham', 5
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'hard' AND character_key = 'abraham');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'hard', 'john-baptist', 6
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'hard' AND character_key = 'john-baptist');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'hard', 'matthew', 7
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'hard' AND character_key = 'matthew');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'hard', 'solomon', 8
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'hard' AND character_key = 'solomon');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'hard', 'noah', 9
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'hard' AND character_key = 'noah');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'hard', 'joseph', 10
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'hard' AND character_key = 'joseph');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'hard', 'jonah', 11
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'hard' AND character_key = 'jonah');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'hard', 'elijah', 12
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'hard' AND character_key = 'elijah');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'hard', 'deborah', 13
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'hard' AND character_key = 'deborah');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'hard', 'samuel', 14
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'hard' AND character_key = 'samuel');

INSERT INTO character_pools (difficulty, character_key, position)
SELECT 'hard', 'mary-magdalene', 15
WHERE NOT EXISTS (SELECT 1 FROM character_pools WHERE difficulty = 'hard' AND character_key = 'mary-magdalene');
