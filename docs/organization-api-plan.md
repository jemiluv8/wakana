# Organizations in Wakana

Discussion draft for the [feature spec](../organization-feature-spec.md). Each increment ends with an API demonstration and a review before the next change. Settings now uses the organization API. Plugins and the compatibility API remain unchanged.

## What belongs to whom?

Members typically accept invitations with a work account or a dedicated account.

- An organization owns its name and membership. A membership gives one user a role in one organization. The creator starts as owner. Check current membership on every request.
- An invitation is a pending offer. Only acceptance creates membership. Keep invitation tokens out of membership records.
- Membership still does not grant access to coding activity. The current dashboard page is a static sample based on the supplied reference image; live organization reporting is not defined yet.

## How it fits the Go API

Use the authenticated group in [internal/api/routes.go](../internal/api/routes.go) under `/api/v1`. Handlers identify the caller, validate requests and return explicit response fields. A service enforces organization permissions. Repository operations scope reads and writes by organization ID and keep related writes atomic. Register new GORM models in [migrations/migrations.go](../migrations/migrations.go) as each feature needs them.

The spec's Go and SQL are sketches. Its route location and binding tags differ from the current chi handlers. Its settings serializer marshals a type instead of a value. Defer settings, permission overrides and database-specific JSON until there is a concrete use case.

## First review — organization CRUD

Add only organizations and memberships. Require a unique normalized slug and a unique organization/user pair. Keep the slug stable. Paths relative to `/api/v1` follow.

| Request | Contract |
| --- | --- |
| POST /organizations | Accept name and optional description. Generate a unique URL slug from the name on the server, then create the organization and owner membership in one transaction. Return the generated slug with 201. |
| GET /organizations | Return only active memberships for the caller, including their role. Return 200 with an empty list for a new user. |
| GET /organizations/{slug} | Return 200 with ID, name, slug, description and caller role. Return the same 404 for missing and inaccessible organizations. |
| PUT /organizations/{slug} | Owner replaces name and description. Omitting description clears it. Return 200. |
| DELETE /organizations/{slug} | Owner permanently removes the organization and its memberships. Return 204. Slug becomes available again. |

Any authenticated user can create an organization. Names must be 3–255 characters after trimming. The server generates a lowercase URL slug from the name using letters and digits, adding a numeric suffix when the base slug is already in use. Descriptions allow up to 1,000 characters. Responses use a `data` envelope except for 204. Members without ownership receive 403 on writes. Outsiders receive 404.

Reject unauthenticated requests with 401, invalid input with 400 and duplicate slugs with 409. Derive ownership from authentication. Never serialize a user model.

Demonstrate with two accounts. A creates Acme and sees it as owner. B sees an empty list and gets 404 for Acme. Test concurrent slug claims, rollback on failed membership creation, repeat migrations and unchanged personal endpoints.

Every organization requires the authenticated creator’s ID in `created_by`. The field is internal and grants no permissions.

## Email invitations and acceptance

1. The owner sends `POST /api/v1/organizations/{slug}/invitations` with `{"email":"member@example.test"}`. The address must identify one existing account. The API returns 201 after SMTP accepts the message. Delivery failure returns 502 and removes the pending invitation. Issuance is limited to ten requests per caller per minute.
2. The recipient signs in and sends `POST /api/v1/organizations/{slug}/invitations/accept` with `{"token":"<token from email>"}`. The single-use token expires after seven days. Only its digest is stored. Success returns 200 and the organization with the caller’s member role.
3. The recipient can confirm membership with `GET /api/v1/organizations/{slug}` or `GET /api/v1/organizations`. The [invitation test](../testing/e2e/organization_invitation_test.go) captures SMTP locally and exercises both reads.

### View and resend invitations

Organization owners and admins can use both endpoints. Regular members receive 403 and outsiders receive 404. Creating a new invitation remains owner-only.

- `GET /api/v1/organizations/{slug}/invitations` returns invitation records with `id`, `email`, `status` (pending, expired or declined) and `expires_at`. Accepted invitations disappear.
- `POST /api/v1/organizations/{slug}/invitations/{invitationID}/resend` takes no body. It sends a fresh seven-day token and invalidates the old one. If SMTP rejects the resend, the previous token and expiry are restored. New invitations and resends share the same rate limit.

## Settings and invitation review

Set `FRONTEND_URI` to the public frontend origin. The email links to `/invitations/{slug}?token=…`. The frontend server saves the invitation in a secure, HTTP-only cookie for one hour and redirects to `/invitation`. Only the latest opened invitation is remembered. Reopen the original email to resume another invitation or recover after the cookie expires.

- The server calls `POST /api/v1/organizations/{slug}/invitations/preview` with the token for the signed-in recipient. A missing or expired session redirects to login. OTP and Google sign-in return to invitation review.
- Acceptance shows a toast and navigates to login without clearing the session. Declining calls `POST /api/v1/organizations/{slug}/invitations/reject`, invalidates the invitation and returns to the dashboard. Declined invitations cannot be resent. The owner can issue a new invitation.
- Settings lists the caller’s organizations. Owners and admins can read `GET /api/v1/organizations/{slug}/members` for member emails and roles. The detail page combines this roster with invitation statuses.
- The workspace selector switches between the personal dashboard and an organization dashboard mockup. It currently displays sample data from the reference image; the data model and presentation need review before live reporting is added.

## Subsequent reviews

| Step | Smallest useful change | Evidence to review |
| --- | --- | --- |
| 2 | Owner revokes pending invitations | Omit tokens and reject acceptance after revocation. |
| 3 | Members can read a minimal roster | Restrict reads to members and exclude private account fields. |
| 4 | Member leaves or owner removes a member | Access ends immediately. Sole owner cannot leave. |
| 5 | Transfer ownership, then review archive and account deletion rules | Concurrent changes preserve one owner. Archived organizations reject access and invitations. |
