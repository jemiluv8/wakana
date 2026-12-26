# Deployment migration for Insights

Run the schema migration once per database with the new backend version before sending traffic to it. Server startup does not run this migration.

For a binary installation, use the same config file and database settings as the server.

```sh
./wakana migrate --config config.yml
```

For the container image, run the migration with the application’s PostgreSQL environment and secrets.

```sh
/app/entrypoint.sh migrate --config /app/config.default.yml
```

The migration adds nullable `human_line_changes` and `ai_line_changes` columns to `heartbeats`. For activity recorded before AI attribution, available signed line-change counts belong to the human total. Rows already stored without a count keep both fields unset and still contribute to activity time. AI totals use only explicit AI counts. Duplicate submissions leave the stored heartbeat as it was first saved.

Start the River worker after the migration. On startup, it creates missing Insights entries for all users and catches up on expired snapshots. The worker refreshes them weekly on Sunday at 00:00 UTC. Each user has one row in the existing key-value table with the key `insights:v1:<user_id>`.

After rollout, open **Insights** below **Projects** and check that the past-year activity loads. To verify the line charts with fresh data, send a heartbeat with line-change counts from a test account before its first snapshot is created.
