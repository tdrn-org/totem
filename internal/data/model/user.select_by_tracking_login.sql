SELECT
    a.id,
    a.name,
    a.default_location_id
FROM
    user a, user_tracking b
WHERE
    a.id = b.user_id AND
    b.login = $1
