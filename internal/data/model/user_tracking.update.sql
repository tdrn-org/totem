UPDATE
    user_tracking
SET
    login = $1,
    password = $2
WHERE
    user_id = $3
