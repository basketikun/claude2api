<h1 align="center">Claude2API</h1>

<p align="center"><a href="README.md">中文</a> | English</p>

<p align="center">Claude2API is a Go-based Claude.ai API-compatible gateway, account pool, and web mirror service. By managing multiple Claude.ai accounts and rotating available accounts automatically, it exposes Claude models through OpenAI API and Anthropic API compatible endpoints for third-party clients, automation scripts, and developer tools. Claude2API supports OpenAI Chat Completions, OpenAI Responses, and Anthropic Messages endpoints, and works with Claude Code, Codex CLI, and any app supporting a custom Base URL. It also provides streaming output, multi-turn conversations, System Prompts, multimodal image input, extended thinking, Function Calling / Tool Use, long-context handling, session cleanup, API key authentication, call logs, and a web admin dashboard. One-command deployment via Docker Compose makes it suitable for personal learning, API adaptation, client integration, and testing.</p>

> [!WARNING]
> Disclaimer:
>
> This project involves reverse-engineering research of Claude.ai web capabilities and is intended strictly for personal learning, technical research, and non-commercial technical exchange.
>
> - Commercial use, monetization, bulk operations, automated abuse, or large-scale invocation is strictly prohibited.
> - Do not use this project to disrupt market order, engage in unfair competition, arbitrage/resell services, or violate Anthropic's Terms of Service or local laws and regulations.
> - Do not use this project to generate, distribute, or assist in generating illegal, violent, pornographic, or minor-related content, or for fraud, deception, harassment, or other unlawful or improper purposes.
> - Users assume all risks, including but not limited to account restrictions, temporary suspensions, permanent bans, and legal liability arising from improper use.
> - This project relies on upstream Claude.ai interfaces; changes to upstream APIs, risk-control policies, or page structure may break parts of its functionality.
> - By using this project, you acknowledge that you fully understand and agree to this disclaimer. Do not test with important, primary, or high-value accounts.

## Quick Start

One-command deployment with Docker Compose:

```bash
git clone https://github.com/basketikun/claude2api.git
cd claude2api
cp config.example.yaml config.yaml
docker compose up -d
```

## Versioning & Update Checks

The root `VERSION` file stores the current version (e.g. `v1.0.0`) and is embedded into the binary at build time. When releasing a new version, update this file and rebuild the binary or Docker image. The running version is shown at the bottom of the admin sidebar alongside a link to GitHub.

Click the version number in the sidebar to open **Release notes**, showing the current version, latest version, and release history by version. The release history is loaded from the bundled `CHANGELOG.md` and does not require GitHub access; a link to the GitHub repository is provided at the bottom of the dialog.

When maintaining `CHANGELOG.md`, keep newer versions at the top: use `## 未发布` or `## v1.0.0 · 2026-08-31` for level-2 headings, `### 新增` / `### 修复` / `### 调整` for level-3 headings, and plain-text bullet lists for changes. When releasing, move items from `未发布` under the new version heading and update `VERSION` accordingly.

The service checks `VERSION` on GitHub's `main` branch at most once per hour using semantic version comparison. When a newer remote version is available, a green dot and the new version number are displayed. If the check fails, the current version is still shown and hovering over it displays the check status; it never reports false updates and never auto-upgrades. Remote checks only work after `VERSION` is published to `main`.

The GitHub icon uses the [official brand asset](https://brand.github.com/foundations/logo), saved locally at `web/github.svg`.

## Core Features

- **Web Mirror**: Provides a Claude.ai web mirror and account pool selector, allowing you to enter the mirror with a random or specific available account while automatically maintaining cookies, browser fingerprint, and session info.
- **Account Pool Management**: Supports bulk importing Claude.ai accounts, automatically fetching email and organization info, inspecting account status, manual refresh, expired-account cleanup, and periodic health checks.
- **Account Rotation**: Automatically rotates available accounts for API requests and retries with another account on failure according to configuration, preventing a single account issue from disrupting service.
- **OpenAI Compatible**: Supports `POST /v1/chat/completions` and `POST /v1/responses` for OpenAI SDKs and clients supporting a custom Base URL.
- **Anthropic Compatible**: Supports `POST /v1/messages` for Anthropic SDKs, Claude Code, and compatible clients.
- **Developer Tools**: Supports configuring Codex CLI and Claude Code against this service's compatible endpoints.
- **Model Listing**: Provides `GET /v1/models`, returning currently supported base models and Thinking variants.
- **Streaming**: Both OpenAI and Anthropic endpoints support streaming and non-streaming responses.
- **Multi-turn Conversations**: Supports System Prompts, user/assistant message history, and multi-turn context assembly.
- **Multimodal Input**: Supports OpenAI and Anthropic Base64 image inputs and uploads them automatically to Claude.ai.
- **Extended Thinking**: Append the `-thinking` suffix to a model name to enable extended thinking mode.
- **Tool Use / Function Calling**: Supports OpenAI `tools / tool_calls`, Responses `function_call`, and Anthropic `tools / tool_use`, across streaming, non-streaming, and tool result round-trips.
- **Long-Context Handling**: Automatically converts prompts exceeding the configured threshold into text attachments to avoid issues with oversized inline contexts.
- **Session Cleanup**: Optionally deletes upstream Claude.ai conversations automatically after each request finishes.
- **API Key Management**: Create, edit, inspect, and delete multiple API keys in the admin UI for pool, mirror, and API authentication, with optional scoping by selected accounts or subscription plans.
- **Online Chat Test**: Built-in multi-turn chat testing page in the admin dashboard with model selection, streaming output, and image upload.
- **Call Logs**: Records timestamp, endpoint, model, account used, response status, input/output tokens, total duration, time-to-first-token, and TPS.
- **Log Details**: Optionally saves full request and response payloads, supporting detail inspection, bulk deletion, and pruning to keep only the latest N entries.
- **Usage Overview**: View daily estimated token trends, request success rate, time-to-first-token, call sources, per-model and per-account usage, and 180-day request activity.
- **Multi-Language Admin UI**: Supports Chinese, English, Spanish, Russian, and Hebrew (`中文 / EN / Español / Русский / עברית`, with automatic RTL layout for Hebrew). Switch languages anytime from the login page or sidebar footer; preferences are saved in browser `localStorage` (`claude2api_lang`) and default to the browser language. Translations run client-side via `web/i18n.js` and locale packs (`web/i18n-*.js`) with zero dependencies and automatic English fallback for new strings.
- **Runtime Configuration**: Adjust outbound proxy, retries, long-context threshold, session cleanup, account health-check interval, and detailed logging directly in the admin dashboard without restarting.

## Account Usage

The account list, account details, and pool cards display the most recently recorded 5-hour and 7-day utilization percentages and reset times (shown in the browser's local time zone). Data is collected passively from `message_limit` events during conversations sent via this service's API or web mirror—no extra probe messages are sent. Refreshing the list only reads the latest stored values; accounts with no usage events show "No data", and once the reset time passes, the last value is kept with a pending-update indicator.

Fields are based on a [real response](internal/service/testdata/message_limit.json) captured on 2026-10-29 from `POST /api/organizations/{org}/chat_conversations/{conv}/completion`: reading `utilization` (`0.16` = 16% used) and `resets_at` (Unix seconds) under `message_limit.windows`. The top-level `resetsAt` is `null` and is not used.

For existing databases, you can run the migration once before starting the upgraded version:

```bash
sqlite3 data/app.db < migrations/20261029_add_account_usage.sql
```

Startup `AutoMigrate` also adds these columns automatically; do not run the SQL migration again on a database already migrated at startup.

## Token Usage Tracking

As verified on 2026-10-29 across standard chats, extended thinking chats, and conversation details, upstream responses do not return input, output, cache, or thinking token counts. The captured [real SSE stream](internal/service/testdata/completion.sse) contains model, text events, quota windows, and end events—token counts cannot be derived from quota percentages.

New records estimate text tokens using `tiktoken-go/tokenizer` with the `cl100k_base` vocabulary rather than dividing UTF-8 byte length by 4. Because `cl100k_base` is an OpenAI tokenizer, it is not guaranteed to match Claude's real token counts closely, and [Anthropic's legacy public tokenizer](https://github.com/anthropics/anthropic-tokenizer-typescript) explicitly does not apply to Claude 3 and newer models. Only official model-returned counts can be used for billing; local estimates are never presented as official usage.

Input estimates count actually sent prompts, text attachments, and style prompts; output estimates assemble content blocks first before counting answers, tool arguments, and visible thinking so streaming chunk boundaries do not skew totals. Overview and logs store "Output & tools" and "Visible thinking" separately while counting each once in the total; compatible API `output_tokens` / `completion_tokens` include both and reuse the same record without counting locally injected `<think>` tags, Markdown wrappers, or error messages. Chat streaming requests can pass `stream_options.include_usage: true` to receive final usage; Messages streaming returns final cumulative usage in `message_delta.usage`.

Images, cache, hidden thinking, existing web chat history, upstream internal prompts, and undisclosed tool overhead are excluded. A `0` for visible thinking only means no visible thinking text was returned, not that zero thinking occurred. Historical records keep their original estimates. All usage numbers in both compatible APIs and the admin dashboard are estimates and must not be used for billing or reconciliation.

API call and web mirror statistics are stored independently in `usage_records` keyed by account, model, and call source; deleting or pruning call logs does not delete usage records. Account details display all-time cumulative usage.

The admin dashboard opens on **Overview**, supporting Today, 7 days, 30 days, 90 days, and All ranges. Model and account tables paginate independently; cache usage is shown as "Not provided"; request activity always covers the last 180 days.

Admin query endpoint: `GET /api/usage?days=30&timezone_offset=-480&group=model&offset=0&limit=10` (protected by admin auth). `days=0` means all time; positive values count back from local midnight; `timezone_offset` uses browser `getTimezoneOffset()` minutes; `group` is `account` or `model`, with optional `account` exact email filter. Responses explicitly mark `token_source: estimated`, `current_token_method: cl100k_base`, and `cache_tokens: null`.

For existing databases, apply `migrations/20261029_add_token_statistics.sql` or let startup `AutoMigrate` add the schema (never run the SQL twice). Detailed logs retain text and parameters while replacing Base64 media payloads with type and length metadata.

## Screenshots

<table width="100%">
  <tr>
    <td width="50%"><img src="https://i.ibb.co/3yMvBm0R/image.png" alt="screenshot 1" border="0"></td>
    <td width="50%"><img src="https://i.ibb.co/zhpt12gG/image.png" alt="screenshot 2" border="0"></td>
  </tr>
  <tr>
    <td width="50%"><img src="https://i.ibb.co/XZ4G85yp/image.png" alt="screenshot 3" border="0"></td>
    <td width="50%"><img src="https://i.ibb.co/LhxVLkYN/image.png" alt="screenshot 4" border="0"></td>
  </tr>
  <tr>
    <td width="50%"><img src="https://i.ibb.co/99v19T70/image.png" alt="screenshot 5" border="0"></td>
    <td width="50%"><img src="https://i.ibb.co/ZpYzPkb9/image.png" alt="screenshot 6" border="0"></td>
  </tr>
  <tr>
    <td width="50%"><img src="https://i.ibb.co/1Y0C0Nyq/image.png" alt="screenshot 7" border="0"></td>
    <td width="50%"><img src="https://i.ibb.co/rK773GJR/image.png" alt="screenshot 8" border="0"></td>
  </tr>
</table>

## Importing Accounts

Open **Accounts** in the admin dashboard, click **Bulk import**, and enter one `sessionKey` per line:

```text
sk-ant-sid01-xxxxxxxx
sk-ant-sid01-yyyyyyyy
```

The import runs in the background and automatically looks up account details. Treat `sessionKey` as an account login credential and store it securely.

### Supported Models

`GET /v1/models` aggregates models supported by available accounts' current plans. `memberships[].organization.claude_ai_bootstrap_models_config` from Claude.ai `GET /api/account` is a general catalog and cannot be treated directly as account entitlements: after filtering out `inactive: true`, models are filtered using `analytics_subscription_plan`. Free accounts retain only Sonnet and Haiku, while Opus and Fable require paid plans per [Claude's official plan guide](https://academy.claude.com/tutorials/choosing-the-right-claude-model). Only models whose `paprika_modes` includes `extended` expose `-thinking` variants. Fields are based on a [real Free account response](internal/service/testdata/account_models.json) captured on 2026-10-29.

Account imports, manual refreshes, and periodic health checks all sync plan and model catalogs. After upgrading, refresh existing accounts first; accounts without recorded plan or model data return an empty list rather than falling back to a hardcoded list. The Accounts page, Chat Test, `/v1/models`, and request scheduling all share the same plan-filtering rules; actual calls remain subject to account quotas and organization permissions.

Existing databases can migrate using `migrations/20261029_add_account_models.sql` and `migrations/20261029_add_account_plan.sql`, or let startup `AutoMigrate` add the columns (choose only one method; do not run the SQL twice).

<details>
<summary><code>GET /v1/models</code></summary>
<br>

Fetch the list of models currently exposed by the service:

```bash
curl http://localhost:8787/v1/models \
  -H "Authorization: Bearer <api-key>"
```

```json
{
  "object": "list",
  "data": [
    {
      "id": "claude-sonnet-4-6",
      "object": "model",
      "created": 1750000000,
      "owned_by": "anthropic"
    }
  ]
}
```

</details>

<details>
<summary><code>POST /v1/chat/completions</code></summary>
<br>

OpenAI Chat Completions compatible endpoint supporting multi-turn conversations, image input (Data URI), and streaming:

```bash
curl http://localhost:8787/v1/chat/completions \
  -H "Authorization: Bearer <api-key>" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "claude-sonnet-4-6",
    "messages": [
      {
        "role": "system",
        "content": "Keep answers concise"
      },
      {
        "role": "user",
        "content": [
          {"type": "text", "text": "Describe this image"},
          {
            "type": "image_url",
            "image_url": {"url": "data:image/png;base64,iVBORw0KGgo..."}
          }
        ]
      }
    ],
    "stream": true
  }'
```

</details>

<details>
<summary><code>POST /v1/responses</code></summary>
<br>

OpenAI Responses API compatible endpoint (`input` accepts either a string or an array of messages):

```bash
curl http://localhost:8787/v1/responses \
  -H "Authorization: Bearer <api-key>" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "claude-sonnet-4-6",
    "instructions": "Keep answers concise",
    "input": [
      {
        "role": "user",
        "content": [
          {"type": "input_text", "text": "Describe this image"},
          {
            "type": "input_image",
            "image_url": "data:image/png;base64,iVBORw0KGgo..."
          }
        ]
      }
    ],
    "stream": false
  }'
```

</details>

<details>
<summary><code>POST /v1/messages</code></summary>
<br>

Anthropic Messages compatible endpoint for clients supporting a custom Anthropic Base URL:

```bash
curl http://localhost:8787/v1/messages \
  -H "x-api-key: <api-key>" \
  -H "anthropic-version: 2023-06-01" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "claude-sonnet-4-6",
    "max_tokens": 1024,
    "system": "Keep answers concise",
    "messages": [
      {
        "role": "user",
        "content": [
          {"type": "text", "text": "Describe this image"},
          {
            "type": "image",
            "source": {
              "type": "base64",
              "media_type": "image/png",
              "data": "iVBORw0KGgo..."
            }
          }
        ]
      }
    ],
    "stream": true
  }'
```

</details>

### Client Integration

Codex CLI can use `/v1/responses` via a custom OpenAI Base URL, and Claude Code can use `/v1/messages` via a custom Anthropic Base URL. Configure both with your service URL and an API key created in the admin dashboard.

## Star History

[![Star History Chart](https://api.star-history.com/svg?repos=basketikun/claude2api&type=Date)](https://www.star-history.com/#basketikun/claude2api&Date)

## Community

- [Linux.do](https://linux.do)
- QQ Group: https://qm.qq.com/q/Shgvco7XEu
