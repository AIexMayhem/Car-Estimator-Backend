# Operations and upgrade notes

## Boundaries

The Compose file is a single-host development and CI stack. Only the HTTP gateway is published. Place a TLS proxy in front of it and restrict access to /metrics. Internal gRPC and database connections assume a trusted network. Use authenticated, encrypted connections before moving them across hosts. Replace the local database bootstrap accounts with scoped migration and runtime roles. Keep JWT signing material and database passwords in a secret manager.

The gateway limits bodies to 1 MiB and concurrent requests to 128. It gives upstream calls a ten-second deadline. Configure per-client rate limits at the edge for login, registration and prediction. A proxied deployment must account for source binding. The application uses the socket peer and User-Agent, ignoring client-supplied forwarding headers.

## Upgrade from a768552

1. Stop writes. Back up both PostgreSQL databases and Redis. Rehearse a restore on isolated volumes. Keep the old image digests and database credentials.
2. Keep the existing Compose project name and volume bindings. Verify the resolved volume names before starting. Never use `down -v` on retained data.
3. Set a random SECRET_KEY of at least 32 bytes in authorization and feed. Both services belong to the same trust boundary. Upgrade the clients to send the access token on profile reads and all feed writes. Old access tokens and unprefixed session keys are incompatible. Users must sign in again.
4. Start one instance per service for the first migration. The auth migration widens email to 254 characters. The feed migration keeps the oldest favorite for each user/listing pair and adds uniqueness and sort indexes. Plan a maintenance window for large tables.
5. Check readiness, sign in with a dedicated test identity and exercise a listing. A 404 on update or delete can indicate that the caller does not own it. The API ignores seller identity when omitted and rejects a conflicting seller ID.

Logout and unregister revoke refresh sessions. Already issued access tokens can remain valid until expiry (15 minutes). Refresh tokens expire after 30 days and rotate on each use. Serialize client refresh calls. Review historical logs and Redis backups under the existing retention policy because earlier versions could store raw tokens.

## Health and diagnosis

- `GET /livez` checks the HTTP process.
- `GET /readyz` checks gRPC serving status for all three backends. It does not probe storage on every request. Monitor database availability separately.
- `GET /metrics` exposes request, 5xx and in-flight counts in Prometheus text format.
- `docker compose ps` and `docker compose logs --tail 100 gateway authorization feed predictor` help isolate startup and migration errors.
- Use DB_MAX_OPEN to tune feed database connections (default 20). Count and page queries use separate snapshots and may briefly disagree during concurrent writes.

## Release and rollback

Protect release tags and allow GitHub Actions to write packages. A version tag on a reviewed commit publishes `ghcr.io/aiexmayhem/car-estimator-backend/{gateway,authorization,feed,predictor}` under the Git SHA and version tags. Record the four registry digests together and pin them in the target environment. Deploy the set to staging, verify readiness and run the smoke test against disposable data before promoting it.

Roll back all four images together. Check schema compatibility before reusing data. Downgrading the email column can fail on long addresses and dropping the unique index cannot recover duplicate favorites. Restore the pre-upgrade backup in isolation if incompatible. Do not retry a dirty migration until the actual schema and failed statement have been reviewed.

## Remaining release gates

Validate the price model on a dated holdout set and establish the currency and rights to the data. Test the actual web client against the new authorization requirements. Run realistic populated-database load and restore drills. Set explicit latency, availability and recovery objectives for the target infrastructure. No external monitoring stack, deployment credentials or production host is provisioned by this repository.
