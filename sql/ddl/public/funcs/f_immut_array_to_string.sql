CREATE OR REPLACE FUNCTION immut_array_to_string(text[], text)
RETURNS text
LANGUAGE sql
IMMUTABLE PARALLEL SAFE STRICT AS
$$
  /*
  PostgreSQL marks built-in functions like array_to_string() as STABLE rather than IMMUTABLE.
  Because they accept anyarray, the array might contain locale- or timezone-dependent types (like timestamptz), meaning their text output could change based on session settings.
  This function is typed to text[] specifically so that it can be marked as IMMUTABLE safely.
  */
  SELECT array_to_string($1, $2);
$$;