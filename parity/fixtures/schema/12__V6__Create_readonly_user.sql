-- Seed read-only user: username=user, password=user?
INSERT INTO app_user (username, password, enabled, password_change_required)
SELECT 'user', '$2b$12$Vv1qQTFHL6cAb5eOpaMrl.dJuU/VvsGnfJYSZNV2XWe.x4k1fK3my', TRUE, FALSE
WHERE NOT EXISTS (SELECT 1 FROM app_user WHERE username = 'user');

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM app_user u, app_role r
WHERE u.username = 'user' AND r.name = 'ROLE_USER'
  AND NOT EXISTS (
      SELECT 1 FROM user_roles ur
      WHERE ur.user_id = u.id AND ur.role_id = r.id
  );
