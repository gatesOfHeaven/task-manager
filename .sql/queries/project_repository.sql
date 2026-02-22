-- name: CreateProjectRepository :one
    insert into project_repositories (team_project_id, url, api_host, access_token, strategy)
    values ($1, $2, $3, $4, $5)
    returning *;

-- name: GetProjectRepositoryByID :one
    select * from project_repositories where id = $1;