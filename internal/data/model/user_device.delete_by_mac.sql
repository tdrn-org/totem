DELETE FROM
    user_device
WHERE
    mac = $1 and
    user_id = $2
