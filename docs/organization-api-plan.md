# Organizations in Wakana

Discussion draft for the [feature spec](../organization-feature-spec.md). Each increment ends with an API demonstration and a review before the next change. No frontend, plugin or compatibility API changes.

## What belongs to whom?

Members typically accept invitations with a work account or a dedicated account.

- An organization owns its name and membership. A membership gives one user a role in one organization. The creator starts as owner. Check current membership on every request.
- An invitation is a pending offer. Only acceptance creates membership. Keep invitation tokens out of membership records.
- Membership grants no access to coding activity. Organization statistics are outside this iteration.

## How it fits the Go API

Use the authenticated group in [internal/api/routes.go](../internal/api/routes.go) under `/api/v1`. Handlers identify the caller, validate requests and return explicit response fields. A service enforces organization permissions. Repository operations scope reads and writes by organization ID and keep related writes atomic. Register new GORM models in [migrations/migrations.go](../migrations/migrations.go) as each feature needs them.

The spec's Go and SQL are sketches. Its route location and binding tags differ from the current chi handlers. Its settings serializer marshals a type instead of a value. Defer settings, permission overrides and database-specific JSON until there is a concrete use case.

## First review — organization CRUD

Add only organizations and memberships. Require a unique normalized slug and a unique organization/user pair. Keep the slug stable. Paths relative to `/api/v1` follow.

| Request | Contract |
| --- | --- |
| POST /organizations | Accept name, slug and optional description. Create organization and owner membership in one transaction. Return 201. |
| GET /organizations | Return only active memberships for the caller, including their role. Return 200 with an empty list for a new user. |
| GET /organizations/{slug} | Return 200 with ID, name, slug, description and caller role. Return the same 404 for missing and inaccessible organizations. |
| PUT /organizations/{slug} | Owner replaces name and description. Omitting description clears it. Return 200. |
| DELETE /organizations/{slug} | Owner permanently removes the organization and its memberships. Return 204. Slug becomes available again. |

Any authenticated user can create an organization. Names must be 3–255 characters after trimming. Slugs are normalized to lowercase and must contain 3–255 ASCII letters or digits. Descriptions allow up to 1,000 characters. Responses use a `data` envelope except for 204. Members without ownership receive 403 on writes. Outsiders receive 404.

Reject unauthenticated requests with 401, invalid input with 400 and duplicate slugs with 409. Derive ownership from authentication. Never serialize a user model.

Demonstrate with two accounts. A creates Acme and sees it as owner. B sees an empty list and gets 404 for Acme. Test concurrent slug claims, rollback on failed membership creation, repeat migrations and unchanged personal endpoints.

Every organization requires the authenticated creator’s ID in `created_by`. The field is internal and grants no permissions.

## Email invitations and acceptance

1. The owner sends `POST /api/v1/organizations/{slug}/invitations` with `{"email":"member@example.test"}`. The address must identify one existing account. The API returns 201 after SMTP accepts the message. Delivery failure returns 502 and removes the pending invitation. Issuance is limited to ten requests per caller per minute.
2. The recipient signs in and sends `POST /api/v1/organizations/{slug}/invitations/accept` with `{"token":"<token from email>"}`. The single-use token expires after seven days. Only its digest is stored. Success returns 200 and the organization with the caller’s member role.
3. The recipient can confirm membership with `GET /api/v1/organizations/{slug}` or `GET /api/v1/organizations`. The [invitation test](../testing/e2e/organization_invitation_test.go) captures SMTP locally and exercises both reads.

### View and resend invitations

Organization owners and admins can use both endpoints. Regular members receive 403 and outsiders receive 404. Creating a new invitation remains owner-only.

- `GET /api/v1/organizations/{slug}/invitations` returns outstanding invitations with `id`, `email`, `status` (pending or expired) and `expires_at`. Accepted invitations disappear.
- `POST /api/v1/organizations/{slug}/invitations/{invitationID}/resend` takes no body. It sends a fresh seven-day token and invalidates the old one. If SMTP rejects the resend, the previous token and expiry are restored. New invitations and resends share the same rate limit.

## Subsequent reviews

| Step | Smallest useful change | Evidence to review |
| --- | --- | --- |
| 2 | Owner revokes pending invitations | Omit tokens and reject acceptance after revocation. |
| 3 | Members can read a minimal roster | Restrict reads to members and exclude private account fields. |
| 4 | Member leaves or owner removes a member | Access ends immediately. Sole owner cannot leave. |
| 5 | Transfer ownership, then review archive and account deletion rules | Concurrent changes preserve one owner. Archived organizations reject access and invitations. |
