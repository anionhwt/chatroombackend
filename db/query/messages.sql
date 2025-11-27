-- name: CreateMessage :one
insert into "messages"(
    "content",
    "message_type",
    "sender_id",
    "room_id"
)values (
         $1,$2,$3,$4
        )
returning *;



