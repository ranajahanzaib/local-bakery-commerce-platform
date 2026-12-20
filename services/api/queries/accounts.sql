-- name: SessionBaker :one
SELECT u.id FROM sessions s JOIN users u ON u.id=s.user_id
WHERE s.token=$1 AND s.expires>now() AND u.role='baker';

-- name: GetLogin :one
SELECT id,password,role FROM users WHERE email=$1;

-- name: CreateSession :exec
INSERT INTO sessions(token,user_id,expires) VALUES($1,$2,now()+interval '24 hours');
