SELECT
  r.id,
  r.user_id,
  r.movie_id,
  to_jsonb(m) || jsonb_build_object(
    'genres',
    COALESCE(
      (SELECT jsonb_agg(
                jsonb_build_object('id', ge.id, 'tmdb_id', ge.tmdb_id, 'name', ge.name)
                ORDER BY ge.name
              )
       FROM junction_movie_to_genre j
       JOIN genre ge ON ge.id = j.genre_id
       WHERE j.movie_id = m.id),
      '[]'::jsonb
    ),
    'keywords',
    COALESCE(
      (SELECT jsonb_agg(
                jsonb_build_object('text', kw.text)
                ORDER BY kw.text
              )
       FROM keyword kw
       WHERE kw.movie_id = m.id),
      '[]'::jsonb
    )
  ) AS movie,
  r.status,
  r.created_at,
  r.updated_at
FROM recommendation r
JOIN movie m ON m.id = r.movie_id
WHERE r.user_id = $1 AND r.status = 'pending'
ORDER BY r.created_at ASC
LIMIT 1;
