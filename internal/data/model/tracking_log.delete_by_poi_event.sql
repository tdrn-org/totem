DELETE FROM
    tracking_log
WHERE
    user_id = $1 AND
    poi = $2 AND
    event = $3