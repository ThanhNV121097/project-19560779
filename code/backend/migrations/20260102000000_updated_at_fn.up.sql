<<<<<<< refs/heads/feature/site-data-from-the-database-be
-- One trigger function every table with an updated_at uses, so every write stamps it (DATA-003.3).
CREATE FUNCTION set_updated_at() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
=======
-- Shared by every table that carries updated_at.
CREATE FUNCTION set_updated_at() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
>>>>>>> refs/heads/main
END;
$$;
