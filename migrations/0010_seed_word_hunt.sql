-- 0010_seed_word_hunt.sql
-- Seeds the Word Hunt puzzles. The grid is stored as a JSON two-dimensional
-- array of single uppercase letters; " " marks a cell that does not belong to
-- an answer and is filled with random letters when the round is built.

INSERT INTO word_hunt_puzzles (id, difficulty, size, title, grid)
SELECT 'faithful-names', 'easy', 8, 'Faithful Names', '[[" "," "," "," ","H"," "," "," "],[" "," "," "," ","A"," "," "," "],[" "," ","C","R","O","S","S"," "],[" "," "," "," ","N"," "," "," "],["L","N"," "," "," "," "," "," "],["R","E","T","E","P"," "," "," "],[" ","D","A","V","I","D"," "," "],[" ","E"," ","H"," "," "," "," "]]'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_puzzles WHERE id = 'faithful-names');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'faithful-names', 'PETER', 'Walked on water toward Jesus.', 'Matthew 14:29'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'faithful-names' AND answer = 'PETER');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'faithful-names', 'NOAH', 'Built the ark.', 'Genesis 6:14'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'faithful-names' AND answer = 'NOAH');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'faithful-names', 'CROSS', 'Where Jesus gave His life.', 'Luke 23:33'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'faithful-names' AND answer = 'CROSS');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'faithful-names', 'EDEN', 'The garden where Adam and Eve lived.', 'Genesis 2:8'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'faithful-names' AND answer = 'EDEN');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'faithful-names', 'LEAH', 'Jacob''s first wife and mother of Judah.', 'Genesis 29:35'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'faithful-names' AND answer = 'LEAH');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'faithful-names', 'DAVID', 'Shepherd boy who became king.', '1 Samuel 16:13'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'faithful-names' AND answer = 'DAVID');

INSERT INTO word_hunt_puzzles (id, difficulty, size, title, grid)
SELECT 'books-and-signs', 'medium', 10, 'Books and Signs', '[[" ","G","E","N","E","S","I","S"," "," "],[" "," "," "," "," "," "," "," "," ","C"],[" ","B"," "," "," "," "," "," ","O"," "],["S","A","A"," "," "," "," ","V","A"," "],[" ","U","L","P"," "," ","E"," ","B","N"],[" "," ","D","T","T","N"," "," ","R","A"],[" "," "," ","O","A","I"," "," ","A","D"],[" "," "," ","N","X","R","S"," ","H","R"],[" "," ","T"," "," ","E"," ","M","A","O"],[" "," "," "," "," "," "," "," ","M","J"]]'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_puzzles WHERE id = 'books-and-signs');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'books-and-signs', 'GENESIS', 'The first book of the Bible.', 'Genesis 1:1'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'books-and-signs' AND answer = 'GENESIS');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'books-and-signs', 'ABRAHAM', 'Father of many nations.', 'Genesis 17:5'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'books-and-signs' AND answer = 'ABRAHAM');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'books-and-signs', 'ALTAR', 'A place where sacrifices were offered.', 'Genesis 8:20'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'books-and-signs' AND answer = 'ALTAR');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'books-and-signs', 'EXODUS', 'The book about Israel leaving Egypt.', 'Exodus 12:51'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'books-and-signs' AND answer = 'EXODUS');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'books-and-signs', 'JORDAN', 'The river where Jesus was baptized.', 'Matthew 3:13'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'books-and-signs' AND answer = 'JORDAN');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'books-and-signs', 'BAPTISM', 'A sign of repentance and new life.', 'Matthew 3:16'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'books-and-signs' AND answer = 'BAPTISM');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'books-and-signs', 'COVENANT', 'God''s solemn promise to His people.', 'Genesis 9:13'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'books-and-signs' AND answer = 'COVENANT');

INSERT INTO word_hunt_puzzles (id, difficulty, size, title, grid)
SELECT 'kingdom-signs', 'hard', 12, 'Kingdom Signs', '[["H","G"," ","M"," "," "," "," ","E"," ","T"," "],["T"," ","E"," ","E"," "," ","L"," ","A"," ","C"],["E","E"," ","T"," ","S","T"," ","B"," "," ","O"],["R"," ","M"," ","H","S","S","E"," "," "," ","M"],["A","G"," ","M","O","S","R","I"," "," "," ","M"],["Z","A"," ","P","A","N","E"," ","A"," "," ","A"],["A","L","A"," ","A","U"," ","M"," ","H"," ","N"],["N","I"," ","C"," "," ","S"," ","A"," "," ","D"],[" ","L","L"," "," "," "," "," "," ","N"," ","M"],[" ","E"," "," "," "," "," "," "," "," ","E","E"],["R","E","S","U","R","R","E","C","T","I","O","N"],["T","E","H","P","O","R","P"," "," "," "," ","T"]]'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_puzzles WHERE id = 'kingdom-signs');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'kingdom-signs', 'RESURRECTION', 'Christ rose on the third day.', 'Matthew 28:6'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'kingdom-signs' AND answer = 'RESURRECTION');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'kingdom-signs', 'EMMAUS', 'Village where the risen Jesus walked with two disciples.', 'Luke 24:13'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'kingdom-signs' AND answer = 'EMMAUS');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'kingdom-signs', 'PROPHET', 'A person who speaks God''s message.', 'Deuteronomy 18:18'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'kingdom-signs' AND answer = 'PROPHET');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'kingdom-signs', 'COMMANDMENT', 'Jesus called love the greatest one.', 'Matthew 22:37-39'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'kingdom-signs' AND answer = 'COMMANDMENT');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'kingdom-signs', 'GETHSEMANE', 'Garden where Jesus prayed before the cross.', 'Matthew 26:36'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'kingdom-signs' AND answer = 'GETHSEMANE');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'kingdom-signs', 'APOSTLE', 'One of the twelve sent by Jesus.', 'Mark 3:14'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'kingdom-signs' AND answer = 'APOSTLE');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'kingdom-signs', 'TABERNACLE', 'The tent where God''s presence dwelt in the wilderness.', 'Exodus 25:8'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'kingdom-signs' AND answer = 'TABERNACLE');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'kingdom-signs', 'MESSIAH', 'The promised Anointed One.', 'John 1:41'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'kingdom-signs' AND answer = 'MESSIAH');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'kingdom-signs', 'NAZARETH', 'The hometown of Jesus.', 'Luke 1:26'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'kingdom-signs' AND answer = 'NAZARETH');

INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference)
SELECT 'kingdom-signs', 'GALILEE', 'Region where Jesus began much of His ministry.', 'Matthew 4:23'
WHERE NOT EXISTS (SELECT 1 FROM word_hunt_words WHERE puzzle_id = 'kingdom-signs' AND answer = 'GALILEE');
