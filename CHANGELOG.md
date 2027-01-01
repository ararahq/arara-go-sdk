# Changelog

## [1.1.0] - 2026-12-31

### Permissions

- Only a signed-in person can change auto-recharge: the API refuses this write to API keys (`403 DASHBOARD_ONLY`). Change it in the dashboard. The method stays in the SDK and reading is unchanged.

### Added
- `Messages.Send` for SMS and e-mail (`Channel`, `Subject`, `HTML`, `ReplyToEmail`) and `BatchMessageRequest.Sender`.
- `MessageResponse.Channel`, `ProviderErrorCode` and `Times`.
- `VerifyWebhookSignature`.
- `Templates.ListAnalytics`; carousel cards, `NumberID` and flow buttons on template creation.
- Media URL on `Conversations.Reply`; `ClearEmail` and `ClearTags` on `ContactPatchRequest`.
- New response fields on campaigns, templates, numbers and wallet transactions.

### Fixed
- `Templates.Analytics` failed to decode the list the API returns.
- Errors whose body is `{"error":"text"}` now carry the message.
- An unset template `Language` is no longer sent as an empty string.
- Limits that cannot clear within the backoff cap are no longer retried.

### Deprecated
- `CampaignRequest.AbTest` and `CampaignAbConfig` (removed from the API), and `Templates.Analytics`.
- `SendMessageRequest.MediaURL` is no longer deprecated.

## [1.0.1] - 2026-11-15

### Changed
- README aligned with the current AraraHQ description. No code changes.

## [1.0.0] - 2026-09-24

First tagged release, aligned with the AraraHQ API contract of 2026-09-24.

### Added
- `Auth.Me` (`GET /auth/me`, ADMIN key) replaces the old current-user call.
- `Messages.Get`, `Messages.SendBatch` (up to 1000 items) and `Messages.ListByBatch`.
- `Templates.Analytics`, `Templates.TemplateAnalytics` and `Templates.FindByName` (list + local filter).
- `OptOuts` resource (`/v1/opt-outs`).
- `CampaignRequest.ScheduledAt`; `interactive`, `location` and `reaction` on `SendMessageRequest`; `MessageResponse.Reason`.
- Generic `Paginated[T]` for `{data, pagination}` responses.
- Typed `*APIError` (with `Unwrap`, so `errors.Is(err, context.Canceled)` works) and helpers `IsPlanFeatureLocked`, `AsPlanFeatureLocked`, `IsAuthError` (401), `IsForbidden` (403 without code, ambiguous) and `IsNotFound`.
- Typed `ChargePayload` on `SendMessageRequest`; full `Template` fields (`availableForSending`, `unavailableReason`, `providerName`, `bodyPreview`, `structureJson`, `variablesSchema`, ...).
- `CampaignListParams` for `Campaigns.List`; local validation of `Messages.SendBatch`.
- `Version` constant, MIT LICENSE, test suite and release workflow.

### Changed
- `Messages.Send`, `Messages.SendBatch` and `Campaigns.Create` always send an `Idempotency-Key` (UUID v4 when not given), reused across retries.
- Retries only happen for GET requests and requests carrying an `Idempotency-Key`; other writes are never repeated.
- `Templates.Get`, `GetStatus` and `Delete` take the template id (UUID), not the name.
- `Templates.List` and `SmartLinks.List` return `*Paginated[T]` and accept page parameters.
- `Error` renamed to `APIError`. Responses without an envelope carry `AUTHENTICATION_ERROR` (401), `FORBIDDEN` (403) or `NOT_FOUND` (404).
- `WithTimeout` no longer mutates a client passed to `WithHTTPClient` and works in any option order; `WithMaxRetries` clamps negatives to 0.
- `MessageResponse.ID` and `TemplateStatus.Category` are nullable (`*string`); `SendMessageRequest.MediaURL` is deprecated.

### Removed
- `Users` (`/users/me` is not reachable with an API key).
- `Organizations` webhook get/update (no route reachable with an API key).
- `APIKeys` (the API rejects key management with an API key).
