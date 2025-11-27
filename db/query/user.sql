-- name: CreateUser :one
insert into "users"(
    "username",
    "hashed_password",
    "nickname",
    "email",
    "last_login_at"
) values(
            $1, $2, $3, $4, $5)
    returning *;


-- name: GetUser :one
select * from "users"
where "user_id"=$1 limit 1;

-- name: GetUserIDFromName :one
select user_id from "users"
where "username"=$1 limit 1;

-- name: ListUser :many
select * from "users"
order by "user_id"
    limit $1
offset $2;

-- name: UpdateUser_nickname :exec
--更新用户昵称状态
update "users"
set "nickname" =$1
where "user_id"=$2;


-- name: DeleteUser :exec
delete from "users"
where "user_id"=$1;

--补全各个表需要的各种操作
