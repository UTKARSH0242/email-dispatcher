# Email Dispatcher

A small Go project that reads a CSV list of recipients and dispatches email messages with worker concurrency.

## Files

- `main.go` - starts the worker pool and loads recipients from the CSV
- `producer.go` - reads `users_indian.csv` and streams recipients over a channel
- `consumer.go` - sends email messages using SMTP workers
- `email.tmpl` - optional email template file
- `go.mod` - Go module definition
- `users_indian.csv` - recipient data source
- `info.md` - additional project notes

## Usage

1. Run a local SMTP testing server on `localhost:1025` (for example, MailHog).
2. Execute:

```bash
go run .
```

## Notes

- The project currently uses `localhost:1025` as the SMTP server.
- Replace SMTP settings in `consumer.go` if you want to use a real mail provider.
