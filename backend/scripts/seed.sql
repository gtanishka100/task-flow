

-- Users
INSERT INTO users (id, name, email, password, created_at)
VALUES (
    'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11',
    'Test User',
    'test@example.com',
    '$2a$12$.Oghr/2gLjlvWpWRhCODSu39jUr32NTsFHTJ8WxLNj9shnWjExT9q',
    NOW()
)
ON CONFLICT (email) DO NOTHING;

-- Project
INSERT INTO projects (id, name, description, owner_id, created_at)
VALUES (
    'b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22',
    'Website Redesign',
    'Q2 redesign of the company website',
    'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11',
    NOW()
)
ON CONFLICT DO NOTHING;

-- Tasks (3 with different statuses)
INSERT INTO tasks (id, title, description, status, priority, project_id, assignee_id, due_date, created_at, updated_at)
VALUES
    (
        'c1eebc99-9c0b-4ef8-bb6d-6bb9bd380a33',
        'Design homepage mockup',
        'Create Figma mockup for the new homepage layout',
        'done',
        'high',
        'b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22',
        'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11',
        '2026-04-10',
        NOW(),
        NOW()
    ),
    (
        'c2eebc99-9c0b-4ef8-bb6d-6bb9bd380a44',
        'Implement responsive navigation',
        'Build the new navbar with mobile hamburger menu',
        'in_progress',
        'high',
        'b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22',
        'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11',
        '2026-04-20',
        NOW(),
        NOW()
    ),
    (
        'c3eebc99-9c0b-4ef8-bb6d-6bb9bd380a55',
        'Write SEO meta tags',
        'Add proper meta descriptions and OG tags to all pages',
        'todo',
        'medium',
        'b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22',
        NULL,
        '2026-04-30',
        NOW(),
        NOW()
    )
ON CONFLICT DO NOTHING;
