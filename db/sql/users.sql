-- name: GetUserByEmail :one
select * from users where email = $1;

-- name: ListUsers :many
select * from users order by email;
