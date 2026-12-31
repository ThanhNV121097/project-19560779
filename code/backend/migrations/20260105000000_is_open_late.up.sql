CREATE FUNCTION is_open_late(d date, due time, today date, now_min integer, grace integer, cutoff_min integer)
RETURNS boolean LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
  SELECT CASE
    WHEN d < today THEN true
    WHEN d > today THEN false
    WHEN due IS NOT NULL THEN now_min > extract(hour from due)::integer * 60
                                      + extract(minute from due)::integer + grace
    ELSE now_min > cutoff_min
  END
$$;
