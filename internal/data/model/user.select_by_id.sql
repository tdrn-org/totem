SELECT
    a.name,
    a.default_location_id
FROM
    user a
WHERE
    a.id = $1
