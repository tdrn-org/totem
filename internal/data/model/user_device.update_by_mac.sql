UPDATE
    user_device
SET
    name = $1
WHERE
    mac = $2 and
    user_id = $3