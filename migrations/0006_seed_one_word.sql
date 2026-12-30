-- 0006_seed_one_word.sql
-- Seeds the One Word clues. Aliases are stored as a JSON array of accepted
-- alternative answers.

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'ark-noah', 'easy', 'ark', 'character', 'Noah', '[]', 'Genesis 6:14'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'ark-noah');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'lions-daniel', 'easy', 'lions', 'character', 'Daniel', '[]', 'Daniel 6:16'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'lions-daniel');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'coat-joseph', 'easy', 'coat', 'character', 'Joseph', '[]', 'Genesis 37:3'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'coat-joseph');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'beginning-genesis', 'easy', 'beginning', 'book', 'Genesis', '[]', 'Genesis 1:1'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'beginning-genesis');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'songs-psalms', 'easy', 'songs', 'book', 'Psalms', '["Psalm"]', 'Psalm 1:1'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'songs-psalms');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'plagues-exodus', 'easy', 'plagues', 'book', 'Exodus', '[]', 'Exodus 9:14'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'plagues-exodus');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'bush-moses', 'medium', 'bush', 'character', 'Moses', '[]', 'Exodus 3:2'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'bush-moses');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'ram-abraham', 'medium', 'ram', 'character', 'Abraham', '[]', 'Genesis 22:13'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'ram-abraham');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'wisdom-solomon', 'medium', 'wisdom', 'character', 'Solomon', '[]', '1 Kings 3:12'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'wisdom-solomon');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'fish-jonah', 'medium', 'fish', 'character', 'Jonah', '[]', 'Jonah 1:17'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'fish-jonah');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'suffering-job', 'medium', 'suffering', 'book', 'Job', '[]', 'Job 1:1'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'suffering-job');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'sayings-proverbs', 'medium', 'sayings', 'book', 'Proverbs', '[]', 'Proverbs 1:1'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'sayings-proverbs');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'chariot-elijah', 'hard', 'chariot', 'character', 'Elijah', '[]', '2 Kings 2:11'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'chariot-elijah');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'thorn-paul', 'hard', 'thorn', 'character', 'Paul', '[]', '2 Corinthians 12:7'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'thorn-paul');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'purple-lydia', 'hard', 'purple', 'character', 'Lydia', '[]', 'Acts 16:14'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'purple-lydia');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'potter-jeremiah', 'hard', 'potter', 'character', 'Jeremiah', '[]', 'Jeremiah 18:1'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'potter-jeremiah');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'apocalypse-revelation', 'hard', 'apocalypse', 'book', 'Revelation', '[]', 'Revelation 1:1'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'apocalypse-revelation');

INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
SELECT 'camel-john', 'hard', 'camel', 'character', 'John the Baptist', '["John"]', 'Mark 1:6'
WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = 'camel-john');
