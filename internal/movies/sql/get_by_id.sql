SELECT
  m.id, 
  m.tmdb_id, 
  m.imdb_id, 
  m.name, 
  m.overview, 
  m.poster,
  m.rating AS imdb_rating,
  (SELECT ROUND(AVG(r.rating), 1) FROM review r WHERE r.movie_id = m.id) AS suggestr_rating,
  COALESCE(
    (SELECT jsonb_agg(
              jsonb_build_object('id', ge.id, 'tmdb_id', ge.tmdb_id, 'name', ge.name)
              ORDER BY ge.name
            )
     FROM junction_movie_to_genre j 
     JOIN genre ge ON ge.id = j.genre_id 
     WHERE j.movie_id = m.id), 
    '[]'::jsonb
  ) AS genres,
  COALESCE(
    (SELECT jsonb_agg(
              jsonb_build_object('text', kw.text)
              ORDER BY kw.text
            )
     FROM keyword kw 
     WHERE kw.movie_id = m.id), 
    '[]'::jsonb
  ) AS keywords,
  m.updated_at,
  m.created_at
FROM movie m
WHERE m.id = $1;
