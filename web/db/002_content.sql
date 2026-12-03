-- Course content the app downloads (lib/content.ts). Safe to run repeatedly.
-- The content is the learner's own copyrighted library: only signed-in,
-- allow-listed accounts may read it, and it is never in the public repo.

-- The verified email Apple last gave each user, so ALLOW_LIST entries
-- that are emails also cover the user's paired devices.
CREATE TABLE IF NOT EXISTS accounts (
  user_id     text PRIMARY KEY,
  email       text NOT NULL,
  updated_at  timestamptz NOT NULL
);

-- One row per course: the first segment of its files' paths.
CREATE TABLE IF NOT EXISTS courses (
  id          text PRIMARY KEY,
  updated_at  timestamptz NOT NULL
);

-- Each file under wiki/private/courses, by its path there. Text is kept
-- here; binary (audio, pictures) lives in Vercel Blob under blob_path.
CREATE TABLE IF NOT EXISTS content_files (
  path          text PRIMARY KEY,
  course        text NOT NULL REFERENCES courses (id),
  sha256        text NOT NULL CHECK (sha256 ~ '^[0-9a-f]{64}$'),
  size          bigint NOT NULL CHECK (size >= 0),
  content_type  text NOT NULL,
  body          text,
  blob_path     text,
  updated_at    timestamptz NOT NULL,
  CHECK ((body IS NULL) <> (blob_path IS NULL))
);
CREATE INDEX IF NOT EXISTS content_files_course ON content_files (course);
CREATE INDEX IF NOT EXISTS content_files_blob_path ON content_files (blob_path) WHERE blob_path IS NOT NULL;
