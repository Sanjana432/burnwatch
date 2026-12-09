# BurnWatch

BurnWatch replays service metrics and shows when a request-based error budget policy would page. The dashboard makes it possible to separate a sustained failure, a brief spike, and missing data before changing an alert threshold.

## Run

~~~sh
go run .
~~~

Open http://127.0.0.1:8091. Start with **Sustained fault** and the 9,990-basis-point objective. The 5- and 60-minute windows burn at 22× and 16.75×, so the fast rule pages. Switch to **One-minute spike** and check that the weighted longer window prevents a page. With **Missing metric bucket**, inspect the received-minute count and the blank rate.

~~~sh
go vet ./...
go test -race ./...
~~~

## Design decisions

- A window covers the half-open interval ending at a fixed UTC minute. Sum requests and failures before dividing. Averaging per-minute ratios would give a low-traffic minute too much influence.
- Burn rate is the observed failure fraction divided by the allowable failure fraction. The fast rule evaluates five and 60 minutes at 14.4×. The slow rule evaluates 30 and 360 minutes at 6×. Each pair must cross its threshold.
- Missing buckets and request-free windows produce an unavailable rate. The fixture guarantees one record per minute. The current endpoint uses generated traces, with no connection to paging or telemetry systems.
- Scanning four windows is linear in the bounded trace length. A continuous collector could use paired rolling sums with explicit handling of late buckets. The replay keeps all sampled values visible for inspection.

The policy follows the [Google SRE multiwindow example](https://sre.google/workbook/alerting-on-slos/). Fixture outcomes illustrate the policy for these inputs.

## Replay an exported trace

~~~sh
go run . replay -trace examples/gapped.csv -end 2026-01-05T12:00:00Z -objective 9990
~~~

Use the CSV header minute,requests,failures and one increasing RFC3339 timestamp per reported minute. The CLI preserves missing minutes as gaps and rejects duplicate instants, including equal instants written with different offsets. The bundled example has four of the last five buckets and keeps the 12:00 row outside the window. Pass a dash as the trace path to read from standard input.
