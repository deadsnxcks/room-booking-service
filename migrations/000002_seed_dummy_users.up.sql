INSERT INTO users (id, email, role) VALUES 
('00000000-0000-0000-0000-000000000001', 'admin@dummy.local', 'admin'),
('00000000-0000-0000-0000-000000000002', 'user@dummy.local', 'user')
ON CONFLICT (id) DO NOTHING;