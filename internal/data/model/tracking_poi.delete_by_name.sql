DELETE FROM
    tracking_poi
WHERE
    user_id = $1 AND
    name = $2
