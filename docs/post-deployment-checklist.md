# Post-deployment checklist for the summary cutover

Run Wakana’s migration command from the deployed Fly Machine. The `--all` flag runs the registered pre- and post-migrations alongside schema migrations, including the [summary cutover](../migrations/20261225_summary_duration_cutover.go).

- [ ] Verify that the new image is running and that workers on the old release have stopped writing summaries. Run the cutover before the new summary aggregation starts. Connect as the app user on one Machine per database. [Fly app status](https://docs.fly.io/flyctl/cmd/fly_status) · [Fly SSH console](https://docs.fly.io/flyctl/cmd/fly_ssh_console)

  ```sh
  fly status --app wakana
  fly ssh console --app wakana --select --user app
  ```

- [ ] Inside the Machine, run the following command using the same configuration as `serve`. The default Fly image uses `/app/config.default.yml`. If your deployment sources its database password from `WAKAPI_DB_PASSWORD_FILE`, export it in the SSH shell first with `export WAKAPI_DB_PASSWORD="$(cat "$WAKAPI_DB_PASSWORD_FILE")"`.

  ```sh
  cd /app
  ./wakana migrate --all --config /app/config.default.yml
  ```

- [ ] Verify the command exits successfully and includes `20261225-summary-duration-cutover` in its output. The cutover records the highest existing summary ID on its first run and keeps that value on later runs.

- [ ] Exit SSH and check app health. Confirm that the health response shows `database_status` equal to `1` and that a day with known activity loads its duration timeline and summary. [Fly health checks](https://docs.fly.io/flyctl/cmd/fly_checks_list)

  ```sh
  fly checks list --app wakana
  curl -fsS https://wakana.io/api/v1/health
  ```
