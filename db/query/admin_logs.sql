-- name: CreateAdmin_logs :one
insert into "admin_logs"(
    "operator_user_id" ,
    "operation_type",
    "reason" ,
    "details" ,
    "is_global" ,
    "related_room_id" ,
    "related_user_id"
)values (
         $1,$2,$3,$4,$5,$6,$7
        )
returning *;
