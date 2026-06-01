# Go ETL Repo (QA + Airflow)

This repo contains the Go ETL code and wrapper scripts used by Airflow.

## What to deploy
- `app/` (Go modules, scripts, commons, models)
- `run-master-data-refresh.sh`
- `run-warm-start-analytics.sh`

## Recommended server path (matches DAGs)
- `/home/ubuntu/exec`

## Build/Run
You can either run via `go run ...` (used in wrappers) or build binaries.

## Config and env vars
The config loader is env-first and only uses a config file if provided.

Env variable naming is based on `section.key` in the ini file:
- `insite_360_portal.username` -> `INSITE_360_PORTAL_USERNAME`
- `postgres.host` -> `POSTGRES_HOST`
- `environment.mock_mode` -> `ENVIRONMENT_MOCK_MODE`

If you want to use a config file, set:
- `CONFIG_FILE=/path/to/osms.ini`

## QA log-only mode (recommended)
Set:
- `ENVIRONMENT_MOCK_MODE=true` or `MOCK_MODE=true`

In this mode, scripts will only log what they would do and will NOT call APIs/DB/Elastic.

## Wrapper scripts (Airflow calls these)
- `./run-master-data-refresh.sh`
- `./run-warm-start-analytics.sh`

Make sure they are executable on the server:
```
chmod +x /home/ubuntu/exec/*.sh
```

## Notes
- Do not commit real `osms.ini` or secrets.
- Use `.env` or your secret manager in QA/Prod.
