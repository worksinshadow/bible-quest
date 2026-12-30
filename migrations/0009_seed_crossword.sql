-- 0009_seed_crossword.sql
-- Seeds the crossword puzzles. The grid is stored as a JSON two-dimensional
-- array where "" is a blocked square, "_" is a space divider inside a
-- multi-word answer, and a single letter is an answer square. Clues link each
-- grid answer to the clue shown to the player.

INSERT INTO crossword_puzzles (id, difficulty, size, title, reference, grid)
SELECT 'in-the-beginning', 'easy', 9, 'In the Beginning', 'Genesis 1:1', '[["","","","","B","R","E","A","D"],["","D","O","V","E","","","",""],["","","","","G","O","D","",""],["","","E","L","I","","","",""],["","","","","N","O","A","H",""],["","","S","I","N","","","",""],["","","","","I","S","A","A","C"],["","Z","I","O","N","","","",""],["","","","","G","R","A","C","E"]]'
WHERE NOT EXISTS (SELECT 1 FROM crossword_puzzles WHERE id = 'in-the-beginning');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'in-the-beginning', 'BREAD', 'Jesus called Himself the ___ of life.', 'John 6:35'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'in-the-beginning' AND answer = 'BREAD');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'in-the-beginning', 'DOVE', 'Bird that returned to Noah with an olive leaf.', 'Genesis 8:11'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'in-the-beginning' AND answer = 'DOVE');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'in-the-beginning', 'GOD', 'The Creator who spoke the world into being.', 'Genesis 1:1'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'in-the-beginning' AND answer = 'GOD');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'in-the-beginning', 'ELI', 'Priest who raised the boy Samuel.', '1 Samuel 3:1'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'in-the-beginning' AND answer = 'ELI');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'in-the-beginning', 'NOAH', 'Builder of the ark.', 'Genesis 6:14'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'in-the-beginning' AND answer = 'NOAH');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'in-the-beginning', 'SIN', 'Missing the mark; what separates us from God.', 'Romans 3:23'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'in-the-beginning' AND answer = 'SIN');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'in-the-beginning', 'ISAAC', 'Son promised to Abraham and Sarah.', 'Genesis 21:3'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'in-the-beginning' AND answer = 'ISAAC');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'in-the-beginning', 'ZION', 'God''s holy hill; another name for Jerusalem.', 'Psalm 2:6'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'in-the-beginning' AND answer = 'ZION');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'in-the-beginning', 'GRACE', 'Unearned favor from God.', 'Ephesians 2:8'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'in-the-beginning' AND answer = 'GRACE');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'in-the-beginning', 'BEGINNING', 'First word of the Bible: "In the ___, God created..."', 'Genesis 1:1'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'in-the-beginning' AND answer = 'BEGINNING');

INSERT INTO crossword_puzzles (id, difficulty, size, title, reference, grid)
SELECT 'twelve-followers', 'easy', 9, 'The Twelve Followers', 'Matthew 10:1', '[["","","","","D","A","V","I","D"],["","","E","L","I","","","",""],["","","","","S","I","N","",""],["I","S","A","A","C","","","",""],["","","","","I","N","N","",""],["","S","H","I","P","","","",""],["","","","","L","A","M","B",""],["","D","O","V","E","","","",""],["","","","","S","O","N","G",""]]'
WHERE NOT EXISTS (SELECT 1 FROM crossword_puzzles WHERE id = 'twelve-followers');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'twelve-followers', 'DAVID', 'Shepherd boy who became king.', '1 Samuel 16:13'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'twelve-followers' AND answer = 'DAVID');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'twelve-followers', 'ELI', 'Priest who raised the boy Samuel.', '1 Samuel 3:1'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'twelve-followers' AND answer = 'ELI');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'twelve-followers', 'SIN', 'Missing the mark; what separates us from God.', 'Romans 3:23'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'twelve-followers' AND answer = 'SIN');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'twelve-followers', 'ISAAC', 'Son promised to Abraham and Sarah.', 'Genesis 21:3'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'twelve-followers' AND answer = 'ISAAC');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'twelve-followers', 'INN', 'There was no room for Mary and Joseph at the ___.', 'Luke 2:7'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'twelve-followers' AND answer = 'INN');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'twelve-followers', 'SHIP', 'Paul sailed on one toward Rome.', 'Acts 27:1'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'twelve-followers' AND answer = 'SHIP');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'twelve-followers', 'LAMB', 'Jesus is called the ___ of God.', 'John 1:29'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'twelve-followers' AND answer = 'LAMB');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'twelve-followers', 'DOVE', 'Bird that returned to Noah with an olive leaf.', 'Genesis 8:11'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'twelve-followers' AND answer = 'DOVE');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'twelve-followers', 'SONG', 'The book of Psalms is a collection of ___.', 'Psalm 1:1'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'twelve-followers' AND answer = 'SONG');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'twelve-followers', 'DISCIPLES', 'Followers of Jesus; He chose twelve of them.', 'Matthew 10:1'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'twelve-followers' AND answer = 'DISCIPLES');

INSERT INTO crossword_puzzles (id, difficulty, size, title, reference, grid)
SELECT 'greatest-commandment', 'medium', 11, 'The Greatest Commandment', 'Matthew 22:37-39', '[["","","","","","C","R","O","S","S",""],["","","","T","W","O","","","","",""],["","","","","","M","O","S","E","S",""],["","","A","D","A","M","","","","",""],["","","","","","A","R","K","","",""],["","","Z","I","O","N","","","","",""],["","","","","","D","A","V","I","D",""],["","S","O","D","O","M","","","","",""],["","","","","","E","L","I","J","A","H"],["C","A","N","A","A","N","","","","",""],["","","","","","T","R","U","T","H",""]]'
WHERE NOT EXISTS (SELECT 1 FROM crossword_puzzles WHERE id = 'greatest-commandment');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'greatest-commandment', 'CROSS', 'Where Jesus gave His life for us.', 'Luke 23:33'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'greatest-commandment' AND answer = 'CROSS');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'greatest-commandment', 'TWO', 'How many of each animal entered the ark?', 'Genesis 6:19'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'greatest-commandment' AND answer = 'TWO');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'greatest-commandment', 'MOSES', 'Leader who parted the Red Sea.', 'Exodus 14:21'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'greatest-commandment' AND answer = 'MOSES');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'greatest-commandment', 'ADAM', 'The first man.', 'Genesis 2:7'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'greatest-commandment' AND answer = 'ADAM');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'greatest-commandment', 'ARK', 'Noah''s floating rescue vessel.', 'Genesis 6:14'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'greatest-commandment' AND answer = 'ARK');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'greatest-commandment', 'ZION', 'God''s holy hill; another name for Jerusalem.', 'Psalm 2:6'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'greatest-commandment' AND answer = 'ZION');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'greatest-commandment', 'DAVID', 'Shepherd boy who became king.', '1 Samuel 16:13'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'greatest-commandment' AND answer = 'DAVID');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'greatest-commandment', 'SODOM', 'City destroyed with Gomorrah.', 'Genesis 19:24'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'greatest-commandment' AND answer = 'SODOM');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'greatest-commandment', 'ELIJAH', 'Prophet taken to heaven in a whirlwind.', '2 Kings 2:11'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'greatest-commandment' AND answer = 'ELIJAH');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'greatest-commandment', 'CANAAN', 'Land promised to Abraham''s descendants.', 'Genesis 12:7'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'greatest-commandment' AND answer = 'CANAAN');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'greatest-commandment', 'TRUTH', 'Jesus said, "I am the way, the ___ and the life."', 'John 14:6'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'greatest-commandment' AND answer = 'TRUTH');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'greatest-commandment', 'COMMANDMENT', 'Jesus called love the greatest ___.', 'Matthew 22:37-39'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'greatest-commandment' AND answer = 'COMMANDMENT');

INSERT INTO crossword_puzzles (id, difficulty, size, title, reference, grid)
SELECT 'day-of-pentecost', 'medium', 11, 'The Day of Pentecost', 'Acts 2:1-4', '[["","","","","","P","S","A","L","M",""],["","","D","O","V","E","","","","",""],["","","","","","N","O","A","H","",""],["","L","I","G","H","T","","","","",""],["","","","","","E","L","I","J","A","H"],["","I","S","A","A","C","","","","",""],["","","","","","O","M","E","G","A",""],["","J","E","S","U","S","","","","",""],["","","","","","T","R","U","T","H",""],["","","","","","","","","","",""],["","","","","","","","","","",""]]'
WHERE NOT EXISTS (SELECT 1 FROM crossword_puzzles WHERE id = 'day-of-pentecost');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'day-of-pentecost', 'PSALM', 'The book of ___ is a collection of songs.', 'Psalm 1:1'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'day-of-pentecost' AND answer = 'PSALM');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'day-of-pentecost', 'DOVE', 'Bird that returned to Noah with an olive leaf.', 'Genesis 8:11'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'day-of-pentecost' AND answer = 'DOVE');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'day-of-pentecost', 'NOAH', 'Builder of the ark.', 'Genesis 6:14'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'day-of-pentecost' AND answer = 'NOAH');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'day-of-pentecost', 'LIGHT', 'Jesus said, "I am the ___ of the world."', 'John 8:12'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'day-of-pentecost' AND answer = 'LIGHT');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'day-of-pentecost', 'ELIJAH', 'Prophet taken to heaven in a whirlwind.', '2 Kings 2:11'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'day-of-pentecost' AND answer = 'ELIJAH');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'day-of-pentecost', 'ISAAC', 'Son promised to Abraham and Sarah.', 'Genesis 21:3'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'day-of-pentecost' AND answer = 'ISAAC');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'day-of-pentecost', 'OMEGA', 'Jesus is the Alpha and the ___.', 'Revelation 22:13'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'day-of-pentecost' AND answer = 'OMEGA');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'day-of-pentecost', 'JESUS', 'The Son of God and Savior.', 'Philippians 2:9'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'day-of-pentecost' AND answer = 'JESUS');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'day-of-pentecost', 'TRUTH', 'Jesus said, "I am the way, the ___ and the life."', 'John 14:6'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'day-of-pentecost' AND answer = 'TRUTH');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'day-of-pentecost', 'PENTECOST', 'The day the Holy Spirit filled the disciples.', 'Acts 2:1-4'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'day-of-pentecost' AND answer = 'PENTECOST');

INSERT INTO crossword_puzzles (id, difficulty, size, title, reference, grid)
SELECT 'on-the-mountain', 'hard', 15, 'The Transfiguration', 'Matthew 17:1-2', '[["","","","","","","","T","E","M","P","L","E","",""],["","","","A","L","T","A","R","","","","","","",""],["","","","","","","","A","P","O","S","T","L","E",""],["","","J","O","R","D","A","N","","","","","","",""],["","","","","","","","S","A","M","S","O","N","",""],["","","","","L","E","A","F","","","","","","",""],["","","","","","","","I","S","A","I","A","H","",""],["","","","","S","O","N","G","","","","","","",""],["","","","","","","","U","R","I","A","H","","",""],["","","","P","E","T","E","R","","","","","","",""],["","","","","","","","A","B","R","A","H","A","M",""],["","P","R","O","P","H","E","T","","","","","","",""],["","","","","","","","I","_","A","M","","","",""],["","J","E","R","I","C","H","O","","","","","","",""],["","","","","","","","N","A","Z","A","R","E","T","H"]]'
WHERE NOT EXISTS (SELECT 1 FROM crossword_puzzles WHERE id = 'on-the-mountain');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'on-the-mountain', 'TEMPLE', 'Solomon built the first one in Jerusalem.', '1 Kings 6:1'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'on-the-mountain' AND answer = 'TEMPLE');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'on-the-mountain', 'ALTAR', 'Place where sacrifices were offered.', 'Genesis 8:20'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'on-the-mountain' AND answer = 'ALTAR');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'on-the-mountain', 'APOSTLE', 'One of the twelve chosen by Jesus.', 'Mark 3:14'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'on-the-mountain' AND answer = 'APOSTLE');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'on-the-mountain', 'JORDAN', 'River where Jesus was baptized.', 'Matthew 3:13'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'on-the-mountain' AND answer = 'JORDAN');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'on-the-mountain', 'SAMSON', 'Judge whose strength was in his hair.', 'Judges 16:17'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'on-the-mountain' AND answer = 'SAMSON');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'on-the-mountain', 'LEAF', 'The dove returned with an olive ___.', 'Genesis 8:11'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'on-the-mountain' AND answer = 'LEAF');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'on-the-mountain', 'ISAIAH', 'Prophet who saw the Lord seated on a throne.', 'Isaiah 6:1'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'on-the-mountain' AND answer = 'ISAIAH');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'on-the-mountain', 'SONG', 'The book of Psalms is a collection of ___.', 'Psalm 1:1'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'on-the-mountain' AND answer = 'SONG');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'on-the-mountain', 'URIAH', 'Bathsheba''s husband, sent to the front lines.', '2 Samuel 11:15'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'on-the-mountain' AND answer = 'URIAH');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'on-the-mountain', 'PETER', 'Disciple who walked on water toward Jesus.', 'Matthew 14:29'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'on-the-mountain' AND answer = 'PETER');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'on-the-mountain', 'ABRAHAM', 'Father of many nations.', 'Genesis 17:5'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'on-the-mountain' AND answer = 'ABRAHAM');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'on-the-mountain', 'PROPHET', 'A person who speaks God''s message.', 'Deuteronomy 18:18'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'on-the-mountain' AND answer = 'PROPHET');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'on-the-mountain', 'IAM', 'God''s name to Moses: "___ that I am." (Reads as I AM.)', 'Exodus 3:14'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'on-the-mountain' AND answer = 'IAM');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'on-the-mountain', 'JERICHO', 'City whose walls fell after Israel marched around it.', 'Joshua 6:20'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'on-the-mountain' AND answer = 'JERICHO');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'on-the-mountain', 'NAZARETH', 'Hometown of Jesus.', 'Luke 1:26'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'on-the-mountain' AND answer = 'NAZARETH');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'on-the-mountain', 'TRANSFIGURATION', 'The moment Jesus'' face shone like the sun on the mountain.', 'Matthew 17:1-2'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'on-the-mountain' AND answer = 'TRANSFIGURATION');

INSERT INTO crossword_puzzles (id, difficulty, size, title, reference, grid)
SELECT 'the-resurrection', 'hard', 15, 'The Resurrection', 'Matthew 28:5-6', '[["","","","P","E","T","E","R","","","","","","",""],["","","","","","","","E","M","M","A","U","S","",""],["","","","J","E","S","U","S","","","","","","",""],["","","","","","","","U","R","I","A","H","","",""],["","","E","S","T","H","E","R","","","","","","",""],["","","","","","","","R","E","B","E","K","A","H",""],["","","","G","R","A","C","E","","","","","","",""],["","","","","","","","C","A","N","A","A","N","",""],["","P","R","O","P","H","E","T","","","","","","",""],["","","","","","","","I","S","A","I","A","H","",""],["","J","E","R","I","C","H","O","","","","","","",""],["","","","","","","","N","A","Z","A","R","E","T","H"],["","","","","","","","","","","","","","",""],["","","","","","","","","","","","","","",""],["","","","","","","","","","","","","","",""]]'
WHERE NOT EXISTS (SELECT 1 FROM crossword_puzzles WHERE id = 'the-resurrection');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'the-resurrection', 'PETER', 'Disciple who walked on water toward Jesus.', 'Matthew 14:29'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'the-resurrection' AND answer = 'PETER');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'the-resurrection', 'EMMAUS', 'Village where the risen Jesus walked with two disciples.', 'Luke 24:13'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'the-resurrection' AND answer = 'EMMAUS');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'the-resurrection', 'JESUS', 'The Son of God, risen from the dead.', '1 Corinthians 15:3-4'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'the-resurrection' AND answer = 'JESUS');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'the-resurrection', 'URIAH', 'Bathsheba''s husband, sent to the front lines.', '2 Samuel 11:15'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'the-resurrection' AND answer = 'URIAH');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'the-resurrection', 'ESTHER', 'Queen who saved the Jews in Persia.', 'Esther 4:14'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'the-resurrection' AND answer = 'ESTHER');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'the-resurrection', 'REBEKAH', 'Isaac''s wife, who watered the camels.', 'Genesis 24:67'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'the-resurrection' AND answer = 'REBEKAH');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'the-resurrection', 'GRACE', 'Unearned favor from God.', 'Ephesians 2:8'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'the-resurrection' AND answer = 'GRACE');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'the-resurrection', 'CANAAN', 'Land promised to Abraham''s descendants.', 'Genesis 12:7'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'the-resurrection' AND answer = 'CANAAN');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'the-resurrection', 'PROPHET', 'A person who speaks God''s message.', 'Deuteronomy 18:18'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'the-resurrection' AND answer = 'PROPHET');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'the-resurrection', 'ISAIAH', 'Prophet who saw the Lord seated on a throne.', 'Isaiah 6:1'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'the-resurrection' AND answer = 'ISAIAH');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'the-resurrection', 'JERICHO', 'City whose walls fell after Israel marched around it.', 'Joshua 6:20'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'the-resurrection' AND answer = 'JERICHO');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'the-resurrection', 'NAZARETH', 'Hometown of Jesus.', 'Luke 1:26'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'the-resurrection' AND answer = 'NAZARETH');

INSERT INTO crossword_clues (puzzle_id, answer, clue, reference)
SELECT 'the-resurrection', 'RESURRECTION', 'Christ rose on the third day.', 'Matthew 28:5-6'
WHERE NOT EXISTS (SELECT 1 FROM crossword_clues WHERE puzzle_id = 'the-resurrection' AND answer = 'RESURRECTION');
