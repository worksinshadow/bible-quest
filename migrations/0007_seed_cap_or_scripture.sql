-- 0007_seed_cap_or_scripture.sql
-- Seeds the Cap or Scripture rounds. scripture is 1 for real Bible passages
-- and 0 for caps; caps carry an explanation instead of a reference.

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'easy-john-3-16', 'easy', 'John 3:16', 'For God so loved the world that he gave his one and only Son, that whoever believes in him shall not perish but have eternal life.', 1, '["John 3:16","Matthew 6:8","1 John 1:1","Non-scripture"]', ''
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'easy-john-3-16');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'easy-1-john-4-8', 'easy', '1 John 4:8', 'Whoever does not love does not know God, because God is love.', 1, '["1 John 4:8","1 John 3:8","1 John 2:8","Non-scripture"]', ''
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'easy-1-john-4-8');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'easy-psalm-23-1', 'easy', 'Psalm 23:1', 'The Lord is my shepherd, I lack nothing.', 1, '["Psalm 23:1","Proverbs 3:5","Romans 12:12","Non-scripture"]', ''
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'easy-psalm-23-1');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'easy-cap-romans-15-13', 'easy', '', 'May You have the hope fill you with all joy and peace as you trust in your heart, so that you may overflow with hope by the power of the Holy Spirit.', 0, '["Romans 15:13","Matthew 6:8","John 16:33","Non-scripture"]', 'This is a cap version of Romans 15:13, it says that May the God fill you with joy and peace as you trust him'
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'easy-cap-romans-15-13');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'easy-joshua-1-8', 'easy', 'Joshua 1:8', 'Keep this Book of the Law always on your lips; meditate on it day and night, so that you may be careful to do everything written in it. Then you will be prosperous and successful.', 1, '["Joshua 1:8","Joshua 1:9","Joshua 1:7","Non-scripture"]', ''
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'easy-joshua-1-8');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'easy-cap-psalm-23-1', 'easy', '', 'The Lord is the captain; I shall not wander. He makes me rest beside quiet rivers every afternoon.', 0, '["Psalm 23:1","Genesis 1:1","Proverbs 3:5","Non-scripture"]', 'Psalm 23:1 says “The Lord is my shepherd,” not “the captain.”'
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'easy-cap-psalm-23-1');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'medium-cap-proverbs-3-5', 'medium', '', 'Trust in the Lord with all your heart; and depend on your own understanding.', 0, '["Proverbs 3:5","Psalm 23:1","Luke 6:31","Non-scripture"]', 'Proverbs 3:5 says that we do not depend on our understanding'
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'medium-cap-proverbs-3-5');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'medium-luke-6-31', 'medium', 'Luke 6:31', 'Do to others as you would like them to do to you.', 1, '["Luke 6:31","Matthew 5:43","John 15:23","Non-scripture"]', ''
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'medium-luke-6-31');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'medium-philippians-4-13', 'medium', 'Philippians 4:13', 'For I can do everything through Christ, who gives me strength.', 1, '["Philippians 4:13","Romans 8:28","Joshua 1:8","Non-scripture"]', ''
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'medium-philippians-4-13');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'medium-cap-proverbs-3-5-lean', 'medium', '', 'Trust in the Lord with all your heart, and lean on your own understanding whenever it feels right.', 0, '["Proverbs 3:5","Psalm 23:1","Luke 6:31","Non-scripture"]', 'Proverbs 3:5 says to lean not on your own understanding, with no “whenever it feels right” clause.'
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'medium-cap-proverbs-3-5-lean');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'medium-cap-luke-6-31', 'medium', '', 'Do to others as you wish they would do to you, but only after they have first been kind.', 0, '["Luke 6:31","Matthew 6:8","John 3:16","Non-scripture"]', 'Luke 6:31 has no condition that others must be kind first.'
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'medium-cap-luke-6-31');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'medium-cap-philippians-4-13', 'medium', '', 'I can do all things through patience, because it strengthens me every day.', 0, '["Philippians 4:13","Romans 8:28","Joshua 1:8","Non-scripture"]', 'Philippians 4:13 says strength comes through Christ, not through patience.'
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'medium-cap-philippians-4-13');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'medium-cap-1-timothy-6-10', 'medium', '', 'Money is the root cause of all evil.', 0, '["1 Timothy 6:10","Proverbs 3:5","Matthew 6:24","Non-scripture"]', '1 Timothy 6:10 says “For the love of money is the root of all kinds of evil,” not simply “Money.”'
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'medium-cap-1-timothy-6-10');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'hard-romans-8-28', 'hard', 'Romans 8:28', 'And we know that all things work together for good to them that love God, to them who are the called according to his purpose.', 1, '["Romans 8:28","Philippians 4:13","Joshua 1:8","Non-scripture"]', ''
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'hard-romans-8-28');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'hard-joshua-1-8', 'hard', 'Joshua 1:8', 'This book of the law shall not depart out of thy mouth; but thou shalt meditate therein day and night, that thou mayest observe to do according to all that is written therein: for then thou shalt make thy way prosperous, and then thou shalt have good success.', 1, '["Joshua 1:8","Romans 8:28","Psalm 23:1","Non-scripture"]', ''
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'hard-joshua-1-8');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'hard-1-john-1-1', 'hard', '1 John 1:1', 'That which was from the beginning, which we have heard, which we have seen with our eyes, which we have looked upon, and our hands have handled, of the Word of life;', 1, '["1 John 1:1","John 3:16","Matthew 6:8","Non-scripture"]', ''
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'hard-1-john-1-1');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'hard-cap-romans-8-28', 'hard', '', 'All things work together for good to them that love the Lord, if they are also wise and patient.', 0, '["Romans 8:28","Philippians 4:13","Joshua 1:8","Non-scripture"]', 'Romans 8:28 adds “who are the called according to his purpose,” not “if they are also wise and patient.”'
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'hard-cap-romans-8-28');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'hard-cap-joshua-1-8', 'hard', '', 'The law of the Lord was written on stone, and Joshua read it every morning beside the river.', 0, '["Joshua 1:8","Romans 8:28","Psalm 23:1","Non-scripture"]', 'Joshua 1:8 is about meditating on the Book of the Law, not reading it beside a river.'
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'hard-cap-joshua-1-8');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'hard-cap-john-3-16', 'hard', '', 'For God so loved the world that he gave his only begotten Son, that whosoever believeth in him might receive earthly treasures.', 0, '["John 3:16","1 John 1:1","Matthew 6:8","Non-scripture"]', 'John 3:16 promises everlasting life, not earthly treasures.'
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'hard-cap-john-3-16');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'hard-john-11-35', 'hard', 'John 11:35', 'Jesus wept.', 1, '["John 11:35","John 1:35","John 11:25","Non-scripture"]', ''
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'hard-john-11-35');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'hard-cap-john-11-35', 'hard', '', 'Jesus wept because the snack table ran out of fish and bread.', 0, '["John 11:35","John 12:35","Mark 11:35","Non-scripture"]', 'John 11:35 is simply “Jesus wept.” It says nothing about snacks.'
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'hard-cap-john-11-35');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'hard-1-corinthians-13-4', 'hard', '1 Corinthians 13:4', 'Charity suffereth long, and is kind; charity envieth not; charity vaunteth not itself, is not puffed up,', 1, '["1 Corinthians 13:4","1 Corinthians 13:14","1 Corinthians 3:14","Non-scripture"]', ''
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'hard-1-corinthians-13-4');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'hard-cap-1-corinthians-13-4', 'hard', '', 'Love is patient, love is kind, and love never steals the last slice of pizza.', 0, '["1 Corinthians 13:4","1 Corinthians 13:14","1 Corinthians 3:14","Non-scripture"]', '1 Corinthians 13:4 says love is patient and kind; the pizza line is the cap.'
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'hard-cap-1-corinthians-13-4');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'hard-proverbs-27-17', 'hard', 'Proverbs 27:17', 'Iron sharpeneth iron; so a man sharpeneth the countenance of his friend.', 1, '["Proverbs 27:17","Proverbs 27:7","Proverbs 17:27","Non-scripture"]', ''
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'hard-proverbs-27-17');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'hard-cap-proverbs-27-17', 'hard', '', 'As iron sharpens iron, so one friend sharpens another at the gym.', 0, '["Proverbs 27:17","Proverbs 27:7","Proverbs 17:27","Non-scripture"]', 'Proverbs 27:17 is about people sharpening one another, not a gym workout.'
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'hard-cap-proverbs-27-17');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'hard-psalm-119-105', 'hard', 'Psalm 119:105', 'Thy word is a lamp unto my feet, and a light unto my path.', 1, '["Psalm 119:105","Psalm 119:15","Psalm 19:105","Non-scripture"]', ''
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'hard-psalm-119-105');

INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
SELECT 'hard-cap-psalm-119-105', 'hard', '', 'Your word is a lamp for my feet, a flashlight for my phone, and the Wi-Fi password on my path.', 0, '["Psalm 119:105","Psalm 119:15","Psalm 19:105","Non-scripture"]', 'Psalm 119:105 mentions a lamp and a light, not flashlights or Wi-Fi.'
WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = 'hard-cap-psalm-119-105');
