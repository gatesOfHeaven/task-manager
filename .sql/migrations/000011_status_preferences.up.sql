create table status_preferences (
    id        uuid        primary key default gen_random_uuid(),
    status_id uuid        not null references statuses(id) on delete cascade,
    org_id    uuid        references organizations(id) on delete cascade,
    user_id   uuid        references users(id) on delete cascade,
    position  int         not null,

    constraint chk_status_preference_owner check (
        (org_id is not null and user_id is null) or
        (org_id is null     and user_id is not null)
    )
);

create unique index status_preferences_status_org_idx
    on status_preferences (status_id, org_id)
    where org_id is not null;

create unique index status_preferences_status_user_idx
    on status_preferences (status_id, user_id)
    where user_id is not null;

-- Backfill: seed preferences for all system statuses for every existing org.
insert into status_preferences (status_id, org_id, position)
select
    s.id,
    o.id,
    row_number() over (partition by o.id order by s.created_at asc) - 1
from organizations o
cross join statuses s
where s.is_default = true
  and s.deleted_at is null
on conflict do nothing;
