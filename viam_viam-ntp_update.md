# Model viam:viam-ntp:update

A generic service that queries `pool.ntp.org` over SNTP and steps the host's system clock, hourly and on demand. The server, the one-hour interval, the 5s timeout, and the 100ms threshold below which a correction is not worth applying are all fixed.

The background loop always runs; `sync_on_start` only controls whether the first check happens immediately instead of an hour in. A failed check (e.g. at boot, before the network is up) is retried after 15s, then 30s, 1m and so on up to the hour, instead of waiting the full hour.

Changing the clock needs privileges: root on Linux (or `CAP_SYS_TIME`) and macOS, Administrator on Windows. Without them `query` and `status` still work and `update` fails with a clear error. Check `can_set_clock` in `status` to see where you stand.

Clock writes work on every platform the module builds for:

| Platform          | Implementation                                               |
|-------------------|--------------------------------------------------------------|
| Linux (+ Android) | `clock_settime(CLOCK_REALTIME)`, nanosecond resolution       |
| macOS (+ iOS)     | `settimeofday`; turn off `systemsetup -setusingnetworktime`  |
| Windows           | `SetSystemTime`, millisecond resolution; needs Administrator |

## Configuration

```json
{
  "sync_on_start": true
}
```

### Attributes

| Name            | Type | Inclusion | Default | Description                                                      |
|-----------------|------|-----------|---------|------------------------------------------------------------------|
| `sync_on_start` | bool | Optional  | `false` | Run one update immediately at startup, ahead of the hourly loop. |
| `hw_sync`       | bool | Optional  | `false` | After each successful update or `set_time`, write the time to the hardware clock (RTC, as UTC), so the next boot starts from the right time. Linux only. |
| `timezone`      | string | Optional | none  | IANA zone name (e.g. `"UTC"`, `"America/New_York"`) to set as the host's timezone when the service starts. Linux only; see below. |

### Example Configuration

Keep a Raspberry Pi with no RTC on time from boot:

```json
{
  "sync_on_start": true
}
```

On a machine with an RTC (e.g. a Raspberry Pi with a battery), also keep the RTC right:

```json
{
  "sync_on_start": true,
  "hw_sync": true
}
```

Run the machine in UTC:

```json
{
  "sync_on_start": true,
  "timezone": "UTC"
}
```

### Timezone

When `timezone` is set, the service points `/etc/localtime` at that zone each time it starts (on boot and on every config change), and does nothing if it is already set. It uses `timedatectl set-timezone` where systemd is running, and otherwise replaces the `/etc/localtime` symlink itself and in both cases updates `/etc/timezone` if that file exists. The zone must be installed under `/usr/share/zoneinfo` (the `tzdata` package). Like setting the clock, this needs root.

Processes that are already running, viam-server and this module included, keep the zone they started with until they restart, so `status`'s `timezone`/`local_time` may show the old zone until then. A failure to set the zone is logged and shown as `timezone_error` in `status`; it does not stop the clock sync.

## DoCommand

Commands take either form:

```json
{"update": {"force": true}}
{"command": "update", "force": true}
```

### `query`

Reports what the server says. Never touches the clock.

```json
{"query": {}}
```

Returns `server`, `ntp_time`, `system_time`, `offset` / `offset_ms` (positive means the local clock is behind), `round_trip_ms`, and `stratum`.

### `update` (alias `sync`)

Queries NTP and steps the clock.

```json
{"update": {}}
{"update": {"force": true}}
```

| Argument  | Type | Description                                     |
|-----------|------|-------------------------------------------------|
| `force`   | bool | Apply the correction even if it is under 100ms. |
| `dry_run` | bool | Measure and report without writing the clock.   |

Returns the `query` fields plus `applied` (bool) and, when the write was skipped, a `reason`.

### `set_time`

Sets the clock directly, for machines with no route to an NTP server.

```json
{"set_time": {"time": "2026-08-17T17:28:22Z"}}
{"set_time": {"unix": 1786001302.5}}
```

Supply either `time` (RFC3339) or `unix` (epoch seconds). `dry_run` is honored.

### `status`

```json
{"status": {}}
```

Returns the current `system_time` / `local_time` / `timezone`, the `server`, `sync_interval`, `sync_on_start`, `hw_sync`, `configured_timezone` and `timezone_error` (when `timezone` is set), `can_set_clock` (does this process hold the privilege to write the clock), and `last_sync` — the result of the most recent attempt, whether from the loop or a command, including any error. `last_sync` is `null` until the first attempt.

## Command line

The module also builds a small CLI for checking a machine without configuring it into a robot:

```sh
go run ./cmd/cli        # query only
sudo go run ./cmd/cli -set   # query and set
```
