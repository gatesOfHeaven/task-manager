select * from users;

delete from users where id = '21456bc9-ee5f-44af-90ae-400055de7350';

delete from organizations;

select * from org_invites;

select * from organization_roles;


UPDATE organization_roles                                                                                                                                        
SET org_permissions     = '{org:read,org:update,org:delete,org:statistics}',                                                                                     
    members_permissions = '{members:invite,members:update,members:delete}',                                                                                      
    roles_permissions   = '{roles:create,roles:update,roles:delete}'                                                                                             
WHERE id = '84a65642-7c09-4df8-9933-1a7f2ced7711';       

select * from project_roles;

update project_roles 
set permissions = '{project:create,project:read,project:update,project:delete,project:manage_members,project:manage_roles,project:manage_sprints,project:manage_repositories,project:manage_plugins}'
where id = '7dc675d6-3dd1-4434-9f6a-6f537ef252eb';

update project_roles
set task_permissions = '{task:create,
    task:read,
    task:update,
    task:delete,
    task:assign,
    task:manage_tags}'
where id = '7dc675d6-3dd1-4434-9f6a-6f537ef252eb';
 
 SELECT id, "user", role FROM project_members                                                                                                                     
  WHERE project = '29c79f68-0127-4e67-bca5-e70ecf0d434c';   

  SELECT id, name, deleted_at FROM project_roles                                                                                                                 
  WHERE project = '29c79f68-0127-4e67-bca5-e70ecf0d434c'; 

delete from organization_members where user = '8bfb80c3-d47a-491c-88fa-f18e0f569518';

select * from organizations where id = '7116eb0b-9703-4e5b-87cd-0eed5978ef68';

select * from users where id = '8bfb80c3-d47a-491c-88fa-f18e0f569518';
WHERE id = '84a65642-7c09-4df8-9933-1a7f2ced7711';        


select * from project_roles;


update project_roles
set permissions = '{project:create,project:read,project:update,project:delete,project:manage_roles,project:manage_sprints,project:manage_repositories,project:manage_plugins,project:manage_members}'
where id = '11ec7c56-b93f-4a05-b485-24206898c40c';