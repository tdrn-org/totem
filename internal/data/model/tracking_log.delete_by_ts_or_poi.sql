DELETE FROM
    tracking_log
WHERE
    user_id = $1 AND
    (timestamp < $2 OR poi = $3)
