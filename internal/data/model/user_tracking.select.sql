SELECT
    a.login,
    a.password
FROM
    user_tracking a
WHERE
    a.user_id = $1
