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