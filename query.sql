select * from users;

delete from users where id = '21456bc9-ee5f-44af-90ae-400055de7350';

delete from organizations;

select * from org_invites;

select * from organization_roles;

delete from projects;


UPDATE organization_roles                                                                                                                                        
SET org_permissions     = '{org:read,org:update,org:delete,org:statistics}',                                                                                     
    members_permissions = '{members:invite,members:update,members:delete}',                                                                                      
    roles_permissions   = '{roles:create,roles:update,roles:delete}'                                                                                             
WHERE id = '84a65642-7c09-4df8-9933-1a7f2ced7711';       

select * from project_roles;

select * from project_members;

update project_roles 
set permissions = '{project:create,project:read,project:update,project:delete,project:manage_members,project:manage_roles,project:manage_sprints,project:manage_repositories,project:manage_plugins}'
where id = '8731ffe5-0b62-4ea5-a956-843a2fdbb215';

update organization_roles
set org_permissions = '{org:read,org:update,org:delete,org:statistics,org:manage_integrations,org:manage_tags,org:manage_status}'
where id = '95773ed5-2430-466c-8ef8-f82e705fd3e2';
 
 SELECT id, "user", role FROM project_members                                                                                                                     
  WHERE project = '29c79f68-0127-4e67-bca5-e70ecf0d434c';   

  SELECT id, name, deleted_at FROM project_roles                                                                                                                 
  WHERE project = '29c79f68-0127-4e67-bca5-e70ecf0d434c'; 

delete from organization_members where user = '8bfb80c3-d47a-491c-88fa-f18e0f569518';

select * from organizations where id = '7116eb0b-9703-4e5b-87cd-0eed5978ef68';

select * from users where id = '8bfb80c3-d47a-491c-88fa-f18e0f569518';
WHERE id = '84a65642-7c09-4df8-9933-1a7f2ced7711';        

select * from status_preferences;

select * from statuses where id = 'ea8ebc5f-d100-4762-a7ec-e421bc5c41e5';

select * from oauth_accounts;

SELECT * from pull_requests;

select * from pr_comments;
SELECT * from pull_requests;
