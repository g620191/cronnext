# cronnext

A small Go command that prints the next run times for a cron expression. Standard five-field schedules are supported, along with a single comma-separated minute field for quick checks.

    go run . 0,15,30,45 --count 5

Example output:

    2026-04-01 09:00 UTC
    2026-04-01 09:15 UTC

Run the tests with:

    go test ./...

Cron day matching follows the usual OR rule when both day-of-month and day-of-week are restricted.
