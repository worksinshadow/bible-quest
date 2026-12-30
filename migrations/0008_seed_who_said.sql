-- 0008_seed_who_said.sql
-- Seeds the Who Said This Line? questions.

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'let-there-be-light', 'easy', 'Let there be light.', '["Moses","Noah","God","No one in the Bible said this"]', 2, 'Genesis 1:3'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'let-there-be-light');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'brothers-keeper', 'easy', 'Am I my brother''s keeper?', '["Cain","Esau","Abel","No one in the Bible said this"]', 0, 'Genesis 4:9'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'brothers-keeper');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'here-i-am-send-me', 'easy', 'Here am I; send me.', '["Jeremiah","Isaiah","Samuel","No one in the Bible said this"]', 1, 'Isaiah 6:8'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'here-i-am-send-me');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'me-and-my-house', 'easy', 'As for me and my house, we will serve the LORD.', '["David","Joshua","Moses","No one in the Bible said this"]', 1, 'Joshua 24:15'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'me-and-my-house');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'lord-gave-taken', 'easy', 'The LORD gave, and the LORD hath taken away; blessed be the name of the LORD.', '["Solomon","Abraham","Job","No one in the Bible said this"]', 2, 'Job 1:21'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'lord-gave-taken');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'father-forgive-them', 'easy', 'Father, forgive them; for they know not what they do.', '["Stephen","Jesus","Peter","No one in the Bible said this"]', 1, 'Luke 23:34'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'father-forgive-them');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'why-forsaken-me', 'medium', 'My God, my God, why hast thou forsaken me?', '["David","Elijah","Jesus","No one in the Bible said this"]', 2, 'Matthew 27:46'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'why-forsaken-me');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'sinned-against-lord', 'medium', 'I have sinned against the LORD.', '["Saul","David","Judas","No one in the Bible said this"]', 1, '2 Samuel 12:13'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'sinned-against-lord');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'speak-lord-heareth', 'medium', 'Speak, LORD; for thy servant heareth.', '["Eli","Moses","Samuel","No one in the Bible said this"]', 2, '1 Samuel 3:9'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'speak-lord-heareth');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'you-shall-not-surely-die', 'medium', 'Ye shall not surely die.', '["Eve","The serpent","Cain","No one in the Bible said this"]', 1, 'Genesis 3:4'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'you-shall-not-surely-die');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'follow-your-heart', 'medium', 'Follow your heart and do whatever makes you happy.', '["Solomon","David","Paul","No one in the Bible said this"]', 3, 'Not in the Bible'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'follow-your-heart');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'who-told-me-all', 'medium', 'Come, see a man, which told me all things that ever I did.', '["Mary Magdalene","The Samaritan woman","Martha","No one in the Bible said this"]', 1, 'John 4:29'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'who-told-me-all');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'what-is-truth', 'hard', 'What is truth?', '["Thomas","Herod","Pontius Pilate","No one in the Bible said this"]', 2, 'John 18:38'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'what-is-truth');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'great-work-cannot-come-down', 'hard', 'I am doing a great work, so that I cannot come down.', '["Ezra","Nehemiah","Zerubbabel","No one in the Bible said this"]', 1, 'Nehemiah 6:3'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'great-work-cannot-come-down');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'god-helps-those', 'hard', 'God helps those who help themselves.', '["Paul","Solomon","Moses","No one in the Bible said this"]', 3, 'Not in the Bible'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'god-helps-those');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'almost-persuadest-me', 'hard', 'Almost thou persuadest me to be a Christian.', '["Felix","Festus","King Agrippa","No one in the Bible said this"]', 2, 'Acts 26:28'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'almost-persuadest-me');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'let-us-build-a-tower', 'hard', 'Go to, let us build us a city and a tower.', '["Nimrod","The people of Babel","Cain","No one in the Bible said this"]', 1, 'Genesis 11:4'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'let-us-build-a-tower');

INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
SELECT 'i-have-fought-a-good-fight', 'hard', 'I have fought a good fight, I have finished my course, I have kept the faith.', '["Peter","Paul","John","No one in the Bible said this"]', 1, '2 Timothy 4:7'
WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = 'i-have-fought-a-good-fight');
