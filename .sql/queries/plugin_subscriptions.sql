-- name: CreatePluginSubscription :one
insert into plugin_subscriptions (plugin_id, event_type)
values ($1, $2)
returning *;

-- name: GetPluginSubscription :one
select * from plugin_subscriptions
where plugin_id  = $1
  and event_type = $2;

-- name: ListPluginSubscriptions :many
select * from plugin_subscriptions
where plugin_id = $1
order by event_type asc;

-- name: ListPluginsByEventType :many
select p.*
from plugin_subscriptions ps
join plugins p on p.id = ps.plugin_id
where ps.event_type = $1
  and p.deleted_at  is null;

-- name: DeletePluginSubscription :exec
delete from plugin_subscriptions
where plugin_id  = $1
  and event_type = $2;

-- name: DeleteAllPluginSubscriptions :exec
delete from plugin_subscriptions
where plugin_id = $1;
