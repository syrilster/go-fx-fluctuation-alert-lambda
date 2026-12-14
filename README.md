[![Quality Gate Status](https://sonarcloud.io/api/project_badges/measure?project=syrilster_go-fx-fluctuation-alert-lambda&metric=alert_status)](https://sonarcloud.io/dashboard?id=syrilster_go-fx-fluctuation-alert-lambda)

# fx-fluctuation-alert-lambda

An AWS Lambda (Go) that fetches an FX rate from [openexchangerates.org](https://openexchangerates.org) and emails an alert via SES when the rate moves outside a configured range.

## How it works

- Runs on a CloudWatch schedule, hourly from 7:00 AM to 6:00 PM.
- Sends a **LOW** or **HIGH** alert when the rate is at or below `LOWER_BOUND` or at or above `UPPER_BOUND`.
- To avoid repeat emails, the day's first alert is stored in DynamoDB (keyed by a hash of the date, with a 14-hour TTL). Later alerts that day are sent only if the rate moves by more than `thresholdPercent` from that stored value.
- A missing or invalid rate, or a config that fails to load, fails the invocation instead of sending an alert.

## Configuration

Environment variables:

| Variable | Description |
|---|---|
| `CONFIG_PATH` | Config file name, read from `config/` only (e.g. `config/prod.yaml`) |
| `FROM_CURRENCY` / `TO_CURRENCY` | Currency pair, e.g. `AUD` / `INR` |
| `LOWER_BOUND` / `UPPER_BOUND` | Rates that trigger a LOW / HIGH alert |
| `TO_EMAIL` | Alert recipient |
| `APP_ID` | openexchangerates.org app ID |

`config/prod.yaml` holds `exchangeEndpoint`, `thresholdPercent` and `fxTableName`.

## Development

Requires Go 1.27.

```bash
make test   # tests with race detector and coverage (gen/)
make lint   # golangci-lint
make build  # local binary
```

## Deployment

Pushing to `master` deploys automatically: once the **Build and test Go** workflow passes, GitHub Actions builds and deploys the Lambda.

To build the deployment package manually (`provided.al2023` runtime, arm64):

```bash
GOOS=linux GOARCH=arm64 go build -o bootstrap FxTrigger.go
zip deployment.zip bootstrap config/prod.yaml
```
