-- Insert 3000 records into the logs table
DO $$
DECLARE
    i INT;
    random_user UUID;
    actions TEXT[] := ARRAY['Create', 'Update', 'Delete', 'Login', 'Logout', 'View'];
BEGIN
    FOR i IN 1..3000 LOOP
        -- Select a random user_id from the users table
        SELECT id INTO random_user FROM users OFFSET floor(random() * (SELECT COUNT(*) FROM users)) LIMIT 1;

        -- Insert a log record
        INSERT INTO logs (user_id, action, details, timestamp)
        VALUES (
            random_user,
            actions[floor(random() * array_length(actions, 1) + 1)], -- Random action
            CONCAT('Details about action #', i), -- Example details
            NOW() - (INTERVAL '1 day' * floor(random() * 365)) -- Random timestamp within the last year
        );
    END LOOP;
END $$;
