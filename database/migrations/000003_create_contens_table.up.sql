CREATE TABLE IF NOT EXISTS contens (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    excerpt VARCHAR(250) NOT NULL,
    description TEXT NOT NULL,
    image text NULL,
    status VARCHAR(50) Default 'publish',
    tags text NOT NULL,
    created_by_id int REFERENCES users(id) On delete cascade,
    category_id int REFERENCES categories(id) On delete cascade,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_contens_created_by_id ON contens(created_by_id);
CREATE INDEX idx_contens_category_id ON contens(category_id);
