SELECT
    a.lat,
    a.lat_min,
    a.lat_max,
    a.lon,
    a.lon_min,
    a.lon_max,
    a.name
FROM
    tracking_poi a
WHERE
    user_id = $1 AND
    ($2 BETWEEN a.lat_min AND a.lat_max) AND
    ($3 BETWEEN a.lon_min AND a.lon_max)
ORDER BY
    a.name ASC
