-- Run in the existing database named by DB_DATABASE. Both apps use this schema.
SET NAMES utf8mb4;
CREATE TABLE IF NOT EXISTS workshops (
    slug VARCHAR(120) NOT NULL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    category VARCHAR(80) NOT NULL,
    duration VARCHAR(80) NOT NULL,
    description TEXT NOT NULL,
    sort_order INT NOT NULL DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Safe to re-run: existing rows are left intact, including any edits you made.
INSERT INTO workshops (slug, title, category, duration, description, sort_order) VALUES
('making-space', 'Making space for good ideas', 'Design', '90 minutes', 'Turn a blank page into a clear direction. Explore practical sketching and simple ways to develop an idea with other people.', 10),
('web-fundamentals', 'A friendlier introduction to the web', 'Technology', '2 hours', 'Discover how pages, requests and browsers fit together, then build a small page of your own.', 20),
('better-stories', 'Small stories, bigger impact', 'Writing', '60 minutes', 'Find the useful detail in everyday experiences and shape it into a short story people will remember.', 30)
ON DUPLICATE KEY UPDATE slug = workshops.slug;
