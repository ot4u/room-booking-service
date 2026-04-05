-- +goose Up
INSERT INTO users (id, email, role, password_hash)
VALUES
    ('00000000-0000-4000-8000-000000000001'::uuid, 'admin@dummy.local', 'admin', NULL),
    ('00000000-0000-4000-8000-000000000002'::uuid, 'user@dummy.local', 'user', NULL)
ON CONFLICT (id) DO NOTHING;

-- +goose Down
DELETE FROM users
WHERE id IN (
    '00000000-0000-4000-8000-000000000001'::uuid,
    '00000000-0000-4000-8000-000000000002'::uuid
);
