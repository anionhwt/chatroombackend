-- name: CreateGlobal_mute_records :one
insert into "global_mute_records"(
    "muted_user_id" ,
    "expires_at" ,
    "reason" ,
    "is_active" ,
    "admin_id"
)values (
         $1,$2,$3,$4,$5
        )
returning *;