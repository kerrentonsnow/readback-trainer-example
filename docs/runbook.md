# Runbook

**Something looks broken.** Run `docker compose ps`. Any service that is not healthy is your first suspect.

**Trace one request.** Copy `X-Request-ID` from the browser's network tab, then:

```
docker compose logs | grep THE_ID
```

**Start over with an empty database.** This deletes every saved attempt:

```
docker compose down -v
make up
```

**A build fails while downloading models.** Check your connection and run `make up` again. A checksum error means the file changed at the source. Do not bypass it; investigate.

**Port 8080 is taken.** Change the first 8080 in the `web` ports line of `compose.yaml`.
