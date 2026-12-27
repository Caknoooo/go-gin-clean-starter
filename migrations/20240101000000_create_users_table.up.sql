CREATE TABLE IF NOT EXISTS users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name varchar(100) NOT NULL,
    email varchar(255) NOT NULL,
    telp_number varchar(20),
    password varchar(255) NOT NULL,
    role varchar(50) NOT NULL DEFAULT 'user',
    image_url varchar(255),
    is_verified boolean DEFAULT false,
    created_at timestamptz,
    updated_at timestamptz
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users (email);
CREATE INDEX IF NOT EXISTS idx_users_telp_number ON users (telp_number);
