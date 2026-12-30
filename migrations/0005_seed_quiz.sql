-- 0005_seed_quiz.sql
-- Seeds the Bible Quiz questions. Choices are stored as a JSON array and
-- answer is the zero-based index of the correct choice.

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'ark-builder', 'easy', 'Who built the ark?', '["Abraham","Moses","Noah","David"]', 2, 'Genesis 6:14'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'ark-builder');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'first-book', 'easy', 'What is the first book of the Bible?', '["Genesis","Exodus","Matthew","Psalms"]', 0, 'Genesis 1:1'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'first-book');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'garden-serpent', 'easy', 'Which animal spoke to Eve in the garden?', '["Donkey","Camel","Dove","Serpent"]', 3, 'Genesis 3:1'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'garden-serpent');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'first-king', 'easy', 'Who was the first king of Israel?', '["David","Saul","Solomon","Samuel"]', 1, '1 Samuel 10:24'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'first-king');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'jesus-birthplace', 'easy', 'Where was Jesus born?', '["Nazareth","Jerusalem","Bethlehem","Capernaum"]', 2, 'Luke 2:7'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'jesus-birthplace');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'creation-days', 'easy', 'How many days did God take to create the world?', '["Seven","Ten","Forty","Six"]', 3, 'Genesis 1:31'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'creation-days');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'joseph-sold', 'medium', 'Which brother sold Joseph into slavery?', '["Reuben","Levi","Benjamin","Judah"]', 3, 'Genesis 37:26'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'joseph-sold');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'goliath', 'medium', 'What did David use to defeat Goliath?', '["A spear","A sword","A sling and a stone","A bow and arrow"]', 2, '1 Samuel 17:50'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'goliath');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'peter-denial', 'medium', 'Which apostle denied Jesus three times?', '["Andrew","Peter","James","John"]', 1, 'Luke 22:61'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'peter-denial');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'birth-angel', 'medium', 'Which angel announced the birth of Jesus?', '["Michael","Raphael","Gabriel","Uriel"]', 2, 'Luke 1:26'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'birth-angel');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'cana-wine', 'medium', 'What did Jesus turn water into at Cana?', '["Bread","Wine","Oil","Vinegar"]', 1, 'John 2:1'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'cana-wine');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'after-john', 'medium', 'Which book comes immediately after John?', '["Acts","Romans","James","Revelation"]', 0, 'Acts 1:1'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'after-john');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'chariot-fire', 'hard', 'Which prophet was taken up in a chariot of fire?', '["Elisha","Elijah","Enoch","Isaiah"]', 1, '2 Kings 2:11'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'chariot-fire');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'first-martyr', 'hard', 'Who was the first Christian martyr?', '["Stephen","Peter","Paul","James"]', 0, 'Acts 7:59'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'first-martyr');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'twelve-spies', 'hard', 'Which two spies brought back grapes from Canaan?', '["Moses and Aaron","Gideon and Samson","Joshua and Caleb","David and Jonathan"]', 2, 'Numbers 13:23'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'twelve-spies');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'statue-dream', 'hard', 'Which king saw a great statue in a dream?', '["Belshazzar","Nebuchadnezzar","Cyrus","Darius"]', 1, 'Daniel 2:1'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'statue-dream');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'patmos-author', 'hard', 'Who wrote Revelation while exiled on Patmos?', '["Peter","Paul","James","John"]', 3, 'Revelation 1:9'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'patmos-author');

INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
SELECT 'roman-governor', 'hard', 'Which Roman governor sentenced Jesus to be crucified?', '["Herod","Pontius Pilate","Felix","Caesar Augustus"]', 1, 'Matthew 27:26'
WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = 'roman-governor');
