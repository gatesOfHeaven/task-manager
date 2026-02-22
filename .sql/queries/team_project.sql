-- name: CreateTeamProject :one
    insert into team_projects (team_id, name)
    values ($1, $2)
    returning *;

-- name: GetTeamProjectByID :one
    select * from team_projects where id = $1;