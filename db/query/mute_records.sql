-- name: CreateMute_records :one
insert into "mute_records"(
    "member_rel_id" ,
    "expires_at" ,
    "reason",
    "is_active",
    "admin_id"
)values(
    $1,$2,$3,$4,$5
)
returning *;