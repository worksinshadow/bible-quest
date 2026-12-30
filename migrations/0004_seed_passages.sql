-- 0004_seed_passages.sql
-- Seeds the Guess the Mistake passages: one row per passage, one text row per
-- difficulty, and one mistake row per changed phrase (wrong -> correction).

INSERT INTO passages (id, reference)
SELECT 'john-3-16', 'John 3:16'
WHERE NOT EXISTS (SELECT 1 FROM passages WHERE id = 'john-3-16');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'john-3-16', 'easy', 'For God so loved the world that he gave his one and only Son, that whoever believes in him shall not perish but have eternal life.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'john-3-16' AND difficulty = 'easy');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'john-3-16', 'medium', '“For this is how God loved the world: He gave his one and only Son, so that everyone who believes in him will not perish but have eternal life.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'john-3-16' AND difficulty = 'medium');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'john-3-16', 'hard', 'For God so loved the world, that he gave his only begotten Son, that whosoever believeth in him should not perish, but have everlasting life.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'john-3-16' AND difficulty = 'hard');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'john-3-16', 'easy', 'loved', 'love'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'john-3-16' AND difficulty = 'easy' AND wrong = 'loved');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'john-3-16', 'medium', 'not', 'be'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'john-3-16' AND difficulty = 'medium' AND wrong = 'not');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'john-3-16', 'medium', 'will', 'would'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'john-3-16' AND difficulty = 'medium' AND wrong = 'will');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'john-3-16', 'hard', 'but have', 'and not'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'john-3-16' AND difficulty = 'hard' AND wrong = 'but have');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'john-3-16', 'hard', 'should not', 'shall'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'john-3-16' AND difficulty = 'hard' AND wrong = 'should not');

INSERT INTO passages (id, reference)
SELECT 'genesis-1-1', 'Genesis 1:1'
WHERE NOT EXISTS (SELECT 1 FROM passages WHERE id = 'genesis-1-1');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'genesis-1-1', 'easy', 'In the beginning God created the heavens and the earth.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'genesis-1-1' AND difficulty = 'easy');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'genesis-1-1', 'medium', 'In the beginning God created the heavens and the earth.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'genesis-1-1' AND difficulty = 'medium');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'genesis-1-1', 'hard', 'In the beginning God created the heaven and the earth.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'genesis-1-1' AND difficulty = 'hard');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'genesis-1-1', 'easy', 'In', 'From'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'genesis-1-1' AND difficulty = 'easy' AND wrong = 'In');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'genesis-1-1', 'easy', 'beginning', 'start'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'genesis-1-1' AND difficulty = 'easy' AND wrong = 'beginning');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'genesis-1-1', 'medium', 'created', 'made'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'genesis-1-1' AND difficulty = 'medium' AND wrong = 'created');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'genesis-1-1', 'hard', 'beginning', 'begining'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'genesis-1-1' AND difficulty = 'hard' AND wrong = 'beginning');

INSERT INTO passages (id, reference)
SELECT 'psalm-23-1', 'Psalm 23:1'
WHERE NOT EXISTS (SELECT 1 FROM passages WHERE id = 'psalm-23-1');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'psalm-23-1', 'easy', 'The Lord is my shepherd, I lack nothing.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'psalm-23-1' AND difficulty = 'easy');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'psalm-23-1', 'medium', 'The Lord is my shepherd;    I have all that I need.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'psalm-23-1' AND difficulty = 'medium');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'psalm-23-1', 'hard', 'The Lord is my shepherd; I shall not want.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'psalm-23-1' AND difficulty = 'hard');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'psalm-23-1', 'easy', 'lack', 'have'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'psalm-23-1' AND difficulty = 'easy' AND wrong = 'lack');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'psalm-23-1', 'easy', 'my', 'your'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'psalm-23-1' AND difficulty = 'easy' AND wrong = 'my');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'psalm-23-1', 'hard', 'shepherd', 'shephard'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'psalm-23-1' AND difficulty = 'hard' AND wrong = 'shepherd');

INSERT INTO passages (id, reference)
SELECT 'proverbs-3-5', 'Proverbs 3:5'
WHERE NOT EXISTS (SELECT 1 FROM passages WHERE id = 'proverbs-3-5');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'proverbs-3-5', 'easy', 'Trust in the Lord with all your heart    and lean not on your own understanding;'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'proverbs-3-5' AND difficulty = 'easy');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'proverbs-3-5', 'medium', 'Trust in the Lord with all your heart;    do not depend on your own understanding.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'proverbs-3-5' AND difficulty = 'medium');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'proverbs-3-5', 'hard', 'Trust in the Lord with all thine heart; and lean not unto thine own understanding.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'proverbs-3-5' AND difficulty = 'hard');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'proverbs-3-5', 'medium', 'do not depend', 'depend not'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'proverbs-3-5' AND difficulty = 'medium' AND wrong = 'do not depend');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'proverbs-3-5', 'medium', 'your own understanding', 'your own heart'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'proverbs-3-5' AND difficulty = 'medium' AND wrong = 'your own understanding');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'proverbs-3-5', 'hard', 'Trust in the Lord with all thine', 'The Lord trusted your'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'proverbs-3-5' AND difficulty = 'hard' AND wrong = 'Trust in the Lord with all thine');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'proverbs-3-5', 'hard', 'lean not', 'lean'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'proverbs-3-5' AND difficulty = 'hard' AND wrong = 'lean not');

INSERT INTO passages (id, reference)
SELECT 'luke-6-31', 'Luke 6:31'
WHERE NOT EXISTS (SELECT 1 FROM passages WHERE id = 'luke-6-31');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'luke-6-31', 'easy', 'Do to others as you would have them do to you.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'luke-6-31' AND difficulty = 'easy');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'luke-6-31', 'medium', 'Do to others as you would like them to do to you.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'luke-6-31' AND difficulty = 'medium');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'luke-6-31', 'hard', 'And as ye would that men should do to you, do ye also to them likewise.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'luke-6-31' AND difficulty = 'hard');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'luke-6-31', 'hard', 'men', 'they'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'luke-6-31' AND difficulty = 'hard' AND wrong = 'men');

INSERT INTO passages (id, reference)
SELECT 'philippians-4-13', 'Philippians 4:13'
WHERE NOT EXISTS (SELECT 1 FROM passages WHERE id = 'philippians-4-13');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'philippians-4-13', 'easy', 'I can do all this through him who gives me strength.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'philippians-4-13' AND difficulty = 'easy');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'philippians-4-13', 'medium', 'For I can do everything through Christ, who gives me strength.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'philippians-4-13' AND difficulty = 'medium');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'philippians-4-13', 'hard', 'I can do all things through Christ which strengtheneth me.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'philippians-4-13' AND difficulty = 'hard');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'philippians-4-13', 'easy', 'I can', 'you can''t'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'philippians-4-13' AND difficulty = 'easy' AND wrong = 'I can');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'philippians-4-13', 'easy', 'through', 'though'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'philippians-4-13' AND difficulty = 'easy' AND wrong = 'through');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'philippians-4-13', 'medium', 'Christ', 'Jesus'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'philippians-4-13' AND difficulty = 'medium' AND wrong = 'Christ');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'philippians-4-13', 'hard', 'through', 'though'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'philippians-4-13' AND difficulty = 'hard' AND wrong = 'through');

INSERT INTO passages (id, reference)
SELECT 'romans-8-28', 'Romans 8:28'
WHERE NOT EXISTS (SELECT 1 FROM passages WHERE id = 'romans-8-28');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'romans-8-28', 'easy', 'And we know that in all things God works for the good of those who love him, who have been called according to his purpose.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'romans-8-28' AND difficulty = 'easy');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'romans-8-28', 'medium', 'And we know that God causes everything to work together for the good of those who love God and are called according to his purpose for them.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'romans-8-28' AND difficulty = 'medium');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'romans-8-28', 'hard', 'And we know that all things work together for good to them that love God, to them who are the called according to his purpose.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'romans-8-28' AND difficulty = 'hard');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'romans-8-28', 'easy', 'the good', 'better,'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'romans-8-28' AND difficulty = 'easy' AND wrong = 'the good');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'romans-8-28', 'medium', 'God', 'god'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'romans-8-28' AND difficulty = 'medium' AND wrong = 'God');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'romans-8-28', 'medium', 'purpose', 'propose'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'romans-8-28' AND difficulty = 'medium' AND wrong = 'purpose');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'romans-8-28', 'hard', 'God', 'god'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'romans-8-28' AND difficulty = 'hard' AND wrong = 'God');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'romans-8-28', 'hard', 'good', 'god'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'romans-8-28' AND difficulty = 'hard' AND wrong = 'good');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'romans-8-28', 'hard', 'we', 'you'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'romans-8-28' AND difficulty = 'hard' AND wrong = 'we');

INSERT INTO passages (id, reference)
SELECT 'joshua-1-8', 'Joshua 1:8'
WHERE NOT EXISTS (SELECT 1 FROM passages WHERE id = 'joshua-1-8');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'joshua-1-8', 'easy', 'Keep this Book of the Law always on your lips; meditate on it day and night, so that you may be careful to do everything written in it. Then you will be prosperous and successful.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'joshua-1-8' AND difficulty = 'easy');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'joshua-1-8', 'medium', 'Study this Book of Instruction continually. Meditate on it day and night so you will be sure to obey everything written in it. Only then will you prosper and succeed in all you do.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'joshua-1-8' AND difficulty = 'medium');

INSERT INTO passage_texts (passage_id, difficulty, text)
SELECT 'joshua-1-8', 'hard', 'This book of the law shall not depart out of thy mouth; but thou shalt meditate therein day and night, that thou mayest observe to do according to all that is written therein: for then thou shalt make thy way prosperous, and then thou shalt have good success.'
WHERE NOT EXISTS (SELECT 1 FROM passage_texts WHERE passage_id = 'joshua-1-8' AND difficulty = 'hard');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'joshua-1-8', 'medium', 'meditate', 'mediate'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'joshua-1-8' AND difficulty = 'medium' AND wrong = 'meditate');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'joshua-1-8', 'medium', 'prosper', 'generous'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'joshua-1-8' AND difficulty = 'medium' AND wrong = 'prosper');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'joshua-1-8', 'hard', 'meditate', 'medidate'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'joshua-1-8' AND difficulty = 'hard' AND wrong = 'meditate');

INSERT INTO passage_mistakes (passage_id, difficulty, wrong, correction)
SELECT 'joshua-1-8', 'hard', 'shall not', 'shall'
WHERE NOT EXISTS (SELECT 1 FROM passage_mistakes WHERE passage_id = 'joshua-1-8' AND difficulty = 'hard' AND wrong = 'shall not');
