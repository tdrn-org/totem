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
    recorded_at INTEGER NOT NULL,
    lat REAL NOT NULL,
    lng REAL NOT NULL,
    poi TEXT,
    PRIMARY KEY(user_id,recorded_at),
    FOREIGN KEY(user_id) REFERENCES user(id)
);
--
-- EOF
--
