DO $$ 
BEGIN 
    IF EXISTS (
        SELECT 1 FROM information_schema.constraint_column_usage 
        WHERE constraint_name = 'uni_users_email'
    ) THEN 
        ALTER TABLE users DROP CONSTRAINT uni_users_email;
    END IF; 
END $$;
