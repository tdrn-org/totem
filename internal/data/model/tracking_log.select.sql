SELECT
    a.lat,
    a.lon,
    a.poi,
    a.event,
    a.timestamp
FROM
    tracking_log a
WHERE
    user_id = $1
ORDER BY
    a.timestamp DESC
