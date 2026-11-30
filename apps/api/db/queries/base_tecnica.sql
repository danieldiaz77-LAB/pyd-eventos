-- Consulta técnica: sqlc v1.29.0 exige al menos una query.
-- Se reemplaza por las queries de eventos cuando existan.
-- name: VersionServidor :one
SELECT current_setting('server_version_num')::integer AS version;
