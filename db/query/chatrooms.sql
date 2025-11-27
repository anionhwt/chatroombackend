-- name: CreatChatroom :one
insert into "chatrooms"(
                        "room_id",
                        "room_name",
                        "description",
                        "icon_url",
                        "room_type",
                        "access_password",
                        "member_count",
                        "online_count",
                        "room_status",
                        "created_at",
                        "last_active_at"
)values(
        $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11
       )
returning *;

-- name: GetChatRoom :one
select * from "chatrooms"
where "room_id"=$1 limit 1;

