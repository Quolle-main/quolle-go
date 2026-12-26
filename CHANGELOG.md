# Changelog

All notable changes to this package. Versions follow [Semantic Versioning](https://semver.org).

## 1.6.0 — 2026-12-26

### Added
- `Purchases.Report`, `List`, `Get` and `Refund`: tell Quolle about orders and see which campaign earned each (its coupon code, else the last campaign clicked within 7 days).
- `Offers.Create`, `List`, `Get`, `Update`, `UploadCodes`, `ListCodes`, `CheckCode` and `RedeemCode`: coupon offers that give every recipient their own code.
- `OfferID` on `CampaignParams` and `DraftParams`; `Offer` and `Revenue` on `Campaign`.

## 1.5.0 — 2026-12-24

### Added
- Sending: `Cc`, `Bcc`, `ReplyToAll` (several reply-to addresses, up to 10), `Headers` (up to 12 of your own) and `TopicID` on `SendParams`.
- `Emails.Reschedule`, `Emails.Attachments` and `Emails.Share`.
- Campaign drafts: `Campaigns.CreateDraft`, `UpdateDraft`, `Duplicate`, `DeleteDraft` and `SendDraft`. A draft's content is `Campaign.Draft`. `Campaigns.ListPage` pages with `CursorParams` and returns `HasMore`.
- Account-wide contacts: `Contacts.ListAll`, `Retrieve`, `Add`, `Update`, `Delete`, `AddToList`, `RemoveFromList` and `Segments`, by id or email address. `Contacts.Properties` (typed fields) and `Contacts.Imports` (CSV import history). `Phone` on `Contact`.
- `RequestLogs.List` and `RequestLogs.Get`: every request made with your keys in the last 30 days.
- `APIKeys.Rename`, `Templates.Publish`, `Templates.Duplicate`, `Suppressions.CreateMany` and `Suppressions.RemoveMany`.
- `Domains.CheckRecords`: the DNS records with each one's status and the value found.

## 1.4.0 — 2026-12-24

### Added
- `Campaigns.Resume`: send the rest of a campaign your account stopped part-way (an unpaid or lapsed plan, a plan limit, a sending domain that stopped verifying). The API re-checks those first.
- `Hold *CampaignHold` on `CampaignSummary` and `Campaign`: why a campaign is held, or a due scheduled one is waiting, and whether you can resume it. `SourceTemplate` on `Campaign`.
- `Campaigns.Links`, `Campaigns.Report` (the PDF or Excel report as `[]byte`), `Campaigns.FromTemplate`, and `TemplateID` on `CreateCampaignParams`.
- `Client.CallBytes` for any binary response.

### Changed
- `Campaigns.Cancel` also cancels a held campaign.

## 1.3.1 — 2026-12-22

### Fixed
- `Contacts.Create` returned an error when the API flagged a likely mistyped address (e.g. `gamil.com`), although the contact had been created: the warning is an object, and `Contact.Warning` was a string. It is now a `*ContactWarning` (`Code`, `Message`, `Suggestion`, `Confidence`).
- `Contact.Duplicate` is documented correctly: it means the address was already on that list and nothing changed. An existing contact who isn't on the list yet is added and returned without it.

## 1.3.0 — 2026-12-22

The SDK now covers the whole public API, not just sending. Nothing that worked in 1.2 changes.

### Added
- `client.Contacts`: `List`, `Create`, `Remove`, `ResendConfirmation`, and `Import` for CSV files (a multipart upload, with the required `Consent` and optional `Typos`). `Create` returns the existing contact, with `Duplicate` set, when the address was already on the account. `client.Contacts.Lists`: `List`, `Create`, `Update` (incl. double opt-in), `Remove`, `SignupForm`, `SetSignupForm`.
- `client.Segments`: `List`, `Create`, `Update`, `Remove`, `Fields`, `Preview`, `Contacts`.
- `client.Topics`: `List`, `Create`, `Update`, `Remove`, `OptOuts`.
- `client.Suppressions`: `List`, `Create`, `Remove`. `client.Blocklist`: `List`, `Create`, `Remove`.
- `client.Campaigns` (the API's `/v1/broadcasts`): `List`, `Create` (with `IdempotencyKey`), `Get`, `Cancel`, `Preflight`, `Preview`, `Test`, `Recipients`, `Recipient`, `ExportRecipients` (CSV), `SendTimeInsights`, `PlanUsage`.
- `client.Automations`: `List`, `Create`, `Get`, `Update`, `Enable`, `Disable`, `Archive`, `Duplicate`, `Runs`, `Stats`, `Test`, `CancelRun`, and the `Step…` constants for the ten step types.
- `client.Templates`: `List`, `Create`, `Get`, `Update`, `Remove`, `Versions`, `Version`, `Stats`, `Timeseries`. Needs the Quolle API to accept API keys on `/v1/templates` (live from 22 Dec 2026).
- `client.Domains`: `Status`, `SetTracking`, `SetTrackingDomain`, `VerifyTrackingDomain`, `RemoveTrackingDomain`, `ShareRecords`.
- `client.Call` and `client.CallText` for any route, with the same retries and errors; `CallOptions` takes a JSON body, a multipart `Form`, a query and headers.

Settings that can be cleared have a matching `Clear…` field (`ClearTextBody`, `ClearLayout`, `ClearTopic`, …), so a zero value never clears anything by accident. All of these need a full-access API key; a sending-only key gets `restricted_api_key`.

## 1.2.0 — 2026-10-29

### Added
- `client.Domains`: `List`, `Create`, `Get`, `Records`, `Verify`, `Remove`. Add a sending domain, get its DNS records, check DNS on demand, and see verification and warm-up state.
- `client.APIKeys`: `List`, `Create`, `Remove`. Create keys (full access or sending-only, optionally limited to some domains, optionally expiring) and revoke them.
- `client.Webhooks` manages endpoints as well as verifying deliveries: `List`, `Create`, `Get`, `Update`, `Remove`, `Test`, `Deliveries`, `Redeliver`, `RotateSecret`, `Events`.

These need a full-access API key; a sending-only key gets `restricted_api_key`. Requires Quolle API support for API-key access to `/v1/keys` and `/v1/webhooks` (live from 29 Oct 2026).

## 1.1.0 — 2026-10-29

### Added
- `Error.Code`: the API's machine-readable error code (e.g. `monthly_quota_exceeded`). Branch on it, not on the message.
- `SendParams.Type` with `TypeTransactional` / `TypeMarketing`.

### Changed
- Quota limits are no longer retried. `daily_quota_exceeded` and `warmup_limit_exceeded` (and any 429 whose `Retry-After` is over 60 seconds) are returned at once with their code, instead of the client waiting, possibly for hours, before failing. Ordinary rate limits are still retried.

### Unchanged
- Minimum Go version stays 1.21.

## 1.0.0

Attachments; module path `github.com/Quolle-main/quolle-go`.
