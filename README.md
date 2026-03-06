# torii-credits

A [Torii](https://github.com/haratosan/torii) extension that checks your OpenRouter API balance and spending. Shows a usage breakdown and warns you when you're approaching a configurable threshold.

## Features

- **Usage breakdown** — today, this week, this month, and all-time
- **Threshold alerts** — warns when balance (prepaid) falls below threshold, or spend (pay-as-you-go) exceeds it
- **Persistent threshold** — set once via env var, override per-call with the `threshold` parameter
- **Account-aware** — handles prepaid, pay-as-you-go, and free-tier accounts

## Usage

```
# Show balance + usage (prompts to set a threshold if none configured)
check my OpenRouter credits

# Check with a one-time threshold
credits(threshold=5.0)
```

## Installation

```bash
go build -o torii-credits .
cp torii-credits ~/.local/share/torii/extensions/torii-credits/
cp manifest.json ~/.local/share/torii/extensions/torii-credits/
```

Restart Torii to pick up the new extension.

## Configuration

Add to your `config.yaml` under `extensions.env`:

```yaml
extensions:
  env:
    TORII_OPENROUTER_API_KEY: "your-key"
    TORII_CREDITS_THRESHOLD: "10.0"   # optional: warn when spend exceeds this (USD)
```

## Environment Variables

| Variable | Required | Description |
|---|---|---|
| `TORII_OPENROUTER_API_KEY` | Yes | OpenRouter API key |
| `TORII_CREDITS_THRESHOLD` | No | Default alert threshold in USD |

## Threshold Logic

| Account type | Warning triggered when |
|---|---|
| Prepaid (has credit balance) | `limit_remaining < threshold` |
| Pay-as-you-go (no limit) | `total usage > threshold` |
| Free tier | `total usage > threshold` |
