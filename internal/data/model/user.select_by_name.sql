SELECT
    a.id,
    a.default_location_id
FROM
    user a
WHERE
    a.name = $1
