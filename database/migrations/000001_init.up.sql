CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    gender VARCHAR(32) NOT NULL,
    birth_date DATE NOT NULL
);

CREATE TABLE IF NOT EXISTS user_friends (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    friend_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, friend_id),
    CONSTRAINT chk_not_self_friend CHECK (user_id <> friend_id)
);

CREATE INDEX IF NOT EXISTS idx_users_name ON users (name);
CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);
CREATE INDEX IF NOT EXISTS idx_users_gender ON users (gender);
CREATE INDEX IF NOT EXISTS idx_users_birth_date ON users (birth_date);
CREATE INDEX IF NOT EXISTS idx_user_friends_user_id ON user_friends (user_id);
CREATE INDEX IF NOT EXISTS idx_user_friends_friend_id ON user_friends (friend_id);

INSERT INTO users (name, email, gender, birth_date)
VALUES
    ('Amina Sadykova', 'amina.sadykova@example.com', 'female', '2001-01-12'),
    ('Daniyar Ospan', 'daniyar.ospan@example.com', 'male', '2000-03-25'),
    ('Aruzhan Nurgali', 'aruzhan.nurgali@example.com', 'female', '2002-07-14'),
    ('Nursultan Bek', 'nursultan.bek@example.com', 'male', '1999-11-03'),
    ('Aliya Serik', 'aliya.serik@example.com', 'female', '2001-05-20'),
    ('Miras Tulegen', 'miras.tulegen@example.com', 'male', '1998-02-18'),
    ('Aigerim Aman', 'aigerim.aman@example.com', 'female', '2000-09-09'),
    ('Timur Askar', 'timur.askar@example.com', 'male', '2001-12-01'),
    ('Madina Ilyas', 'madina.ilyas@example.com', 'female', '2002-04-17'),
    ('Dias Turar', 'dias.turar@example.com', 'male', '1999-08-22'),
    ('Zarina Bekova', 'zarina.bekova@example.com', 'female', '2003-06-11'),
    ('Yerlan Sapar', 'yerlan.sapar@example.com', 'male', '1998-10-30'),
    ('Kamila Nurs', 'kamila.nurs@example.com', 'female', '2001-02-27'),
    ('Sanzhar Yedil', 'sanzhar.yedil@example.com', 'male', '2000-07-07'),
    ('Aisha Rysbek', 'aisha.rysbek@example.com', 'female', '2002-01-19'),
    ('Ruslan Talgat', 'ruslan.talgat@example.com', 'male', '1997-04-08'),
    ('Tomiris Zhan', 'tomiris.zhan@example.com', 'female', '2001-11-23'),
    ('Arman Toleu', 'arman.toleu@example.com', 'male', '1999-06-02'),
    ('Indira Kuat', 'indira.kuat@example.com', 'female', '2003-03-15'),
    ('Olzhas Nurpeis', 'olzhas.nurpeis@example.com', 'male', '1998-12-29')
ON CONFLICT (email) DO NOTHING;

INSERT INTO user_friends (user_id, friend_id)
VALUES
    (1, 3), (3, 1),
    (1, 4), (4, 1),
    (1, 5), (5, 1),
    (1, 6), (6, 1),
    (1, 7), (7, 1),

    (2, 3), (3, 2),
    (2, 4), (4, 2),
    (2, 5), (5, 2),
    (2, 8), (8, 2),
    (2, 9), (9, 2),

    (6, 8), (8, 6),
    (6, 9), (9, 6),
    (6, 10), (10, 6),
    (6, 11), (11, 6),

    (7, 8), (8, 7),
    (7, 9), (9, 7),
    (7, 10), (10, 7),
    (7, 12), (12, 7),

    (8, 13), (13, 8),
    (9, 14), (14, 9),
    (10, 15), (15, 10),
    (11, 16), (16, 11),
    (12, 17), (17, 12),
    (13, 18), (18, 13),
    (14, 19), (19, 14),
    (15, 20), (20, 15),
    (16, 18), (18, 16),
    (17, 19), (19, 17),
    (18, 20), (20, 18)
ON CONFLICT DO NOTHING;
