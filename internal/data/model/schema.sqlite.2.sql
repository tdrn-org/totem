--
-- User
--
CREATE TABLE user_tracking(
    user_id TEXT NOT NULL,
    password TEXT NOT NULL,
    PRIMARY KEY(user_id),
    FOREIGN KEY(user_id) REFERENCES user(id)
);
--
-- Tracking Log
--
CREATE TABLE tracking_log(
    user_id TEXT NOT NULL,
    lat REAL NOT NULL,
    lon REAL NOT NULL,
    poi TEXT,
    timestamp INTEGER NOT NULL,
    PRIMARY KEY(user_id,timestamp),
    FOREIGN KEY(user_id) REFERENCES user(id)
);
--
-- EOF
--
