# 0005: Separate log categories in the OpenTelemetry Collector

Status: accepted

## Context

Access logs, application logs, and audit logs have different readers, retention
periods, and access rules. The application should not know the storage systems.

## Decision

- The backend writes with `slog` through the OpenTelemetry bridge. Each category has its
  own instrumentation scope: `access`, `app`, or `audit`.
- The backend sends all logs, traces, and metrics to the collector over OTLP.
- The collector routes each category to its own pipeline. Locally, access and
  application logs go to Loki, and audit logs go to an append-only file.
- The backend also writes every record to standard output with a `log.category` field.

## Consequences

- To change a destination, change `dev/otel-collector/config.yaml`, not the code.
- In the collector, each log record of an API call has the trace ID, so Grafana can show the logs of one request.
- The audit event is sent after the database commit. A crash between the two, or a long
  collector outage, loses the event. If audit records must be complete, write them to a
  table in the same transaction and forward them from there.
