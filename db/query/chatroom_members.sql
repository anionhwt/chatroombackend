-- name: CreateChatroom_members :one
insert into "chatroom_members"(
    "user_id" ,
    "room_id" ,
    "last_read_at",
    "member_role" ,
    "is_active"
)values (
         $1,$2,$3,$4,$5
        )
returning *;
