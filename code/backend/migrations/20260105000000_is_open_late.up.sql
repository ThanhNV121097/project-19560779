<<<<<<< refs/heads/feature/manager-orders-add-edit-and-assign-to-drivers-ui
=======
-- The late test of an OPEN order, in SQL, for the aggregates (board charts, report).
-- Go twin: orders.Evaluate; a parity test ties the two together.
-- Minutes are compared as integers of the day: never `due + interval`, which wraps at midnight.
>>>>>>> refs/heads/main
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
