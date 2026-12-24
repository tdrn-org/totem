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
    user_id = $1
ORDER BY
    a.name ASC
