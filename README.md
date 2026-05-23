# 🏠 Real Estate Due Diligence Agent

An AI-powered due diligence engine that detects fraudulent or inflated property improvement claims using a **Three-Way Match** reconciliation — powered by [Google Gemini](https://ai.google.dev/).

## How It Works

The agent cross-references **three independent data streams** for each property asset and uses Gemini (`gemini-2.5-flash`) to produce a structured risk assessment:

| Data Stream | What It Represents | Source |
|---|---|---|
| **Seller Claim** | What the seller says they did | Seller-provided documents (cost, date, contractor) |
| **Visual Truth** | What the property actually looks like | Physical inspection / visual observation |
| **Legal Reality** | What municipal records show | Permit records from local government |

When these three streams don't align — for example, a seller claims a $28K roof replacement but the roof looks 10 years old and no permit exists — the agent flags it as a **critical risk**.

### Pipeline

```
synthetic_cases.json
        │
        ▼
┌───────────────────┐
│   Load Cases      │
└───────┬───────────┘
        │
        ▼
┌───────────────────┐     ┌──────────────┐     ┌──────────────┐
│  Seller Claim     │     │ Visual Truth  │     │ Legal Reality │
│  (documents)      │     │ (inspection)  │     │ (permits)     │
└───────┬───────────┘     └──────┬────────┘     └──────┬────────┘
        │                        │                      │
        └────────────┬───────────┘──────────────────────┘
                     ▼
          ┌─────────────────────┐
          │   Gemini 2.5 Flash  │
          │   (Fraud Auditor)   │
          └──────────┬──────────┘
                     ▼
          ┌─────────────────────┐
          │    Risk Report      │
          │  (structured JSON)  │
          └─────────────────────┘
```

### Output

For each asset, the agent produces a structured `RiskReport`:

```json
{
  "asset_id": "prop_101_roof",
  "risk_level": "Critical",
  "discrepancy_summary": "Seller claims roof replacement for $28,000, but visual inspection shows degraded shingles with moss accumulation, and no permit exists on file.",
  "recommended_actions": [
    "Request proof of contractor work and invoices",
    "Commission independent roof inspection",
    "Verify contractor licensing"
  ],
  "estimated_capex": 32000.00
}
```

## Sample Data

The included [`synthetic_cases.json`](synthetic_cases.json) contains two illustrative cases:

- **`prop_101_hvac`** — ✅ Low risk: Seller claims HVAC replacement; visual inspection confirms new unit; permit is finalized.
- **`prop_101_roof`** — 🚨 Critical risk: Seller claims $28K roof replacement; visual inspection shows heavy degradation and moss; **no permit on file**.

## Prerequisites

- **Go 1.22+**
- A [Gemini API key](https://ai.google.dev/)

## Run Locally

You can run the agent in two ways: as a command-line script or as an HTTP server.

### 1. As a CLI Agent

Runs the pipeline and prints the results to the terminal.

```bash
export GEMINI_API_KEY="your-api-key"
go run ./cmd/agent/
```

### 2. As an HTTP Server (Cloud Run Ready)

Starts a web server on port 8080. When you access it, it evaluates cases and returns JSON.

```bash
export GEMINI_API_KEY="your-api-key"
export PORT=8080 # Optional, defaults to 8080
go run ./cmd/server/
```

Test it in another terminal:
```bash
curl http://localhost:8080
```

## Deploy to Google Cloud Run

This project includes a `Dockerfile` ready for Cloud Run deployment.

1. Ensure you have the `gcloud` CLI installed and authenticated.
2. Run the deploy command from the project root:

```bash
gcloud run deploy due-diligence-agent \
  --source . \
  --set-env-vars GEMINI_API_KEY="your-api-key" \
  --allow-unauthenticated
```

## Tech Stack

- **Language:** Go
- **AI Model:** Gemini 2.5 Flash (via [`google/genai-go`](https://github.com/google/genai-go))
- **Output:** Structured JSON with enforced schema

## Project Structure

```
.
├── cmd/
│   └── agent/
│       └── main.go                  # Slim application entrypoint
├── data/
│   └── synthetic_cases.json         # Sample due diligence cases
├── internal/
│   ├── config/                      # Environment configuration
│   ├── gemini/                      # AI evaluator wrapper
│   ├── models/                      # Pure domain data types
│   ├── pipeline/                    # Workflow orchestration
│   └── repository/                  # Data access layer
├── go.mod                           # Go module definition
├── .env.example                     # Environment variable template
└── .gitignore
```

## License

This project was scaffolded from [Google AI Studio](https://ai.studio).
