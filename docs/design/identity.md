# Identity and sign-in

**Status:** proposed design for M2 under DEC-16 and DEC-26. Owns users, sign-in, sign-in sessions, roles and what each role may do. [api.md](api.md#principals-and-authorisation) owns how a principal reaches an operation. Enrolled devices and native clients are designed with the deliverables that need them (M5, M10), and trusted-proxy mode and finer permissions follow under REQ-08.

A **sign-in session** is what this document calls a session. A playback session, which owns a queue, is a different thing and belongs to playback control.

## What this asks of people

The operator registers Tonary as a client of their identity provider and gives the server five things: the issuer, the client identifier and secret, the address people reach Tonary at, and the group whose members administer it. Nobody creates an account in Tonary; a person exists there from their first sign-in.

A listener opens Tonary and is at the library, by way of the identity provider when it does not already know them. They do not see a Tonary sign-in page, and a session is never renewed in the middle of a track.

When the operator changes someone's groups, Tonary learns of it the next time that person opens the application after a day, and at the latest after thirty days. An administrator who cannot wait ends the person's sessions. This delay is the cost of holding no credential for the identity provider; the alternative is set out under [Sessions](#sessions).

A listener who keeps one page open for thirty days is asked to sign in again, and is told a day ahead so that they can choose the moment.

## Users

A user is a stable internal identifier linked to one issuer and subject. The link never changes and is the only thing that identifies a returning person: a changed name, e-mail address or user name at the provider is the same user. Tonary keeps the display name the provider gave at the last sign-in and nothing else about the person.

A user is created at the first sign-in that maps to a role. A person the provider authenticates who maps to no role gets a page saying that they have no access here and whom to ask, and no user is created.

A user who can no longer sign in keeps their record, and what belongs to them is kept with it. Removing a user together with their data is an administrator's action, and is the only way either is deleted by someone else.

The fixed principal of M1 is a user in everything that is recorded, with an identifier of its own and a name that says what it is. When a deployment moves to an identity provider, what the fixed principal did stays attributed to it, nobody can act as it, and an administrator can remove it like any other user.

## Signing in

The server is the OpenID Connect client. It runs the authorisation code flow with PKCE, keeps the client secret, and validates the issuer, audience, signature, expiry and nonce of the identity token it receives. The browser never holds a token; it holds a session cookie.

- Opening the application without a session, or with one due for renewal, redirects to the identity provider before the application loads, and returns to the address that was asked for. The return address is accepted only as a path within Tonary.
- A flow can be completed only by the browser that began it: the state it carries is bound to a short-lived cookie set when it starts. Someone who is sent the end of another person's flow is therefore not signed in as that person.
- Every sign-in and every renewal issues a new session value and ends the one it replaces.
- An API or media request without a session is refused as `unauthenticated` and is never redirected, so that a client can tell the difference and a failed request never follows a redirect to another origin.

Signing out ends the session in Tonary and shows a signed-out page. It does not sign the person out of the identity provider. The page's sign-in link asks the provider to let the person choose who signs in, so that someone else can use the same browser; without that, the provider would silently return the person who just left. Signing out is a state-changing request and is protected as one.

Letting the browser hold tokens, as a public client, was rejected. Images and audio are fetched by the browser's own machinery, which sends cookies and cannot send a token, so a cookie would be needed in any case, and a token within reach of scripts is one more thing to lose.

One issuer is configured. The fixed principal and an identity provider cannot be configured together, and a deployment that has an ingress uses the identity provider (DEC-19).

## Sessions

A session is a random value in a cookie and a row in PostgreSQL that holds the user, the role, and when the person last signed in. The database stores a digest of the value, so that reading the table does not yield a usable cookie.

The cookie is bound to Tonary's host alone, inaccessible to scripts and sent only over HTTPS. It is sent when a person follows a link to Tonary, so that a shared address and the return from the identity provider arrive signed in, and it is not sent with requests that another site's page makes (`SameSite=Lax`). Plain HTTP is accepted only when the configured address is on localhost.

A session lasts thirty days from the last sign-in. One that is more than a day old is renewed when the application is next opened, by a round trip to the identity provider that is invisible while the provider still knows the person. Renewal reads the person's groups again. Both periods are settings.

Renewal never locks anyone out by failing. The server redirects for renewal only when it can reach the provider, and if the provider answers with an error the existing session carries on until its thirty days are up. If renewal returns a person who now maps to no role, the session ends and they see the no-access page. If it returns a different person, the old session ends and a new one begins for them.

A page that stays open is never redirected, so music is not interrupted by a renewal. A session that reaches thirty days while a page is open ends there. The application says so a day ahead. When it ends, audio that the browser has already fetched plays on, the next fetch is refused, and the application asks the person to sign in.

A person can see and end their own sessions, and an administrator can end anyone's. Ending a session takes effect at once: its next request is refused, and anything it still has open, a stream or a download, is closed.

Keeping a refresh token for each session, and asking the provider at short intervals whether the person and their groups still stand, was rejected for now. It would bring the delay after a group change down to minutes and would never navigate. It also stores a credential for the identity provider per session, depends on how each provider treats refresh tokens and group claims, and adds failure cases to every request path. It becomes the better choice if a deployment needs prompt deprovisioning, and native clients will need token handling of their own (Q-13).

Requests that change state are refused unless they come from Tonary's own origin, judged by the headers browsers attach to say so. The server sets no cross-origin allowance.

## Roles

A role comes from the groups in the identity token, read from a configurable claim. Members of a configured administrator group are administrators. Members of a configured listener group are listeners, and when no listener group is configured, everyone the provider lets sign in to this client is a listener. A person in both is an administrator. With no administrator group configured there is no administrator, which the server reports when it starts.

| Action | Listener | Administrator |
| --- | --- | --- |
| Browse and search the library, fetch artwork and audio | Yes | Yes |
| Play, and control one's own zones, playback sessions and queues | Yes | Yes |
| Read and remove one's own listening history and preferences, and see and end one's own sign-in sessions | Yes | Yes |
| Read library status without filesystem paths | Yes | Yes |
| Start scans and verification, read diagnostics with paths | No | Yes |
| Review, separate, withdraw, purge and retire | No | Yes |
| List users, end another user's sign-in sessions, remove a user | No | Yes |

The administrator role is authority over the installation and the shared library. It is not authority over other people's listening: an administrator cannot read another user's history or control another user's private playback (PP-8).

Each row is enforced in the operation that performs the action, by the domain that owns it, as [api.md](api.md#principals-and-authorisation) requires. What belongs to a user is checked against the principal's identifier and not against a role.

## Where a principal comes from

The middleware in front of every API and media path asks one source for a principal: the fixed principal of M1, or a sign-in session. Trusted-proxy headers, device credentials and tokens for native clients are further sources behind the same seam, and nothing past the middleware knows which one answered.

A request that stays open, a stream or a long download, is checked again while it runs and is closed when its session has ended.

The server learns its own address from configuration and trusts no forwarded header for it, or for the identity of a caller.

Signing in, signing out, a refused sign-in and an ended session are logged with the user's internal identifier. Tokens, cookies, the client secret and claims other than the subject are never logged (EP-7).

## Tests

Sign-in is tested against an identity provider that the test runs in process, with its own keys, so that `scripts/check` needs no network. The cases that must fail are tested as carefully as the one that succeeds: a token from another issuer or for another audience, an expired or unsigned token, a replayed or missing state and nonce, a flow completed by a browser that did not begin it, a return address on another origin, a state-changing request from another site, and a stream that outlives its session.
