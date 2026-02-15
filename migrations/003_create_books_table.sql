-- +migrate Up
CREATE TABLE IF NOT EXISTS books (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    image_url VARCHAR(500),
    release_year INTEGER CHECK (release_year >= 1980 AND release_year <= 2024),
    price INTEGER,
    total_page INTEGER,
    thickness VARCHAR(50),
    category_id INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(255),
    modified_at TIMESTAMP,
    modified_by VARCHAR(255),
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE SET NULL
);

-- +migrate Down
DROP TABLE IF EXISTS books;
