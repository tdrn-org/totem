--
-- User
--
CREATE TABLE user_tracking(
    user_id TEXT NOT NULL,
    login TEXT NOT NULL,
    password TEXT NOT NULL,
    PRIMARY KEY(user_id),
    UNIQUE(login),
    FOREIGN KEY(user_id) REFERENCES user(id)
);
--
-- Tracking Log
--
CREATE TABLE tracking_log(
    user_id TEXT NOT NULL,
    lat REAL NOT NULL,
    lon REAL NOT NULL,
    poi TEXT NOT NULL,
    event TEXT NOT NULL,
    timestamp INTEGER NOT NULL,
    PRIMARY KEY(user_id,poi,event,timestamp),
    FOREIGN KEY(user_id) REFERENCES user(id)
);
CREATE TABLE tracking_poi(
    user_id TEXT NOT NULL,
    lat REAL NOT NULL,
    lat_min REAL NOT NULL,
    lat_max REAL NOT NULL,
    lon REAL NOT NULL,
    lon_min REAL NOT NULL,
    lon_max REAL NOT NULL,
    name TEXT NOT NULL,
    PRIMARY KEY(user_id,name),
    FOREIGN KEY(user_id) REFERENCES user(id)
);
CREATE INDEX idx_tracking_poi_lookup 
ON tracking_poi(user_id,lat_min,lat_max,lon_min,lon_max,name);
--
-- EOF
--
