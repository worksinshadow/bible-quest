-- 0002_seed_users.sql
-- Seeds the admin account that manages game data.
--
--   username: worksinshadow
--   password: 12348765
--
-- The password is stored as a salted PBKDF2-HMAC-SHA256 hash. Change it after
-- the first sign-in through POST /api/account/change-password.

INSERT INTO users (username, password_hash, role, token_version)
SELECT 'worksinshadow', 'pbkdf2-sha256$200000$Rv9NicAE7ccHyGXUU25BpA==$c6Zjdbj70JX75qttExxmtxRMJHx1EP0YW6evWAjqV08=', 'admin', 1
WHERE NOT EXISTS (SELECT 1 FROM users WHERE username = 'worksinshadow');
