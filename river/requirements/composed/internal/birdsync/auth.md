package birdsync

# Authentication and account ownership

Credentials, JWT authorization, account ownership, and authentication scope for [`birdsync`](README.md).

## Included requirements

- [product.oauthPKCE](../../../local/product/auth.md#oauthpkce) — OAuth 2.0 PKCE is the primary authentication method, with --login and --logout
- [product.credentialsFromEnvironment](../../../local/product/auth.md#credentialsfromenvironment) — INAT_API_TOKEN overrides saved OAuth credentials; INAT_USER_ID is optional
- [product.promptForMissingCredentials](../../../local/product/auth.md#promptformissingcredentials) — Unauthenticated runs start OAuth PKCE login or prompt only for missing claims
- [product.tokenFraming](../../../local/product/auth.md#tokenframing) — Both bare tokens and JSON-framed tokens are accepted
- [product.unauthorizedSaysRefreshToken](../../../local/product/auth.md#unauthorizedsaysrefreshtoken) — A 401 tells the user how to re-authenticate or refresh their token
- [product.credentialsNeverLogged](../../../local/product/auth.md#credentialsneverlogged) — Credentials are never written to the log
- [tech.credentialsNeverExposed](../../../local/tech/safety.md#credentialsneverexposed) — Credentials are never logged, echoed, or written outside the 0600 credentials file

## Composed requirements

## jwtInAuthorizationHeader

**birdsync authenticates with the user's JWT in the Authorization header**

Composed from: [inatapi.jwtAuthorization](../../../imported/inaturalist.org/inatapi/inatapi.md#jwtauthorization),
[decisions.oauthPKCEAndCredentialStorage](../../../decisions/decisions.md#oauthpkceandcredentialstorage)

Goals: [goals.birdersKeepOneRecord](../../../../goals/goals.md#birderskeeponerecord), [goals.accountsStaySafe](../../../../goals/goals.md#accountsstaysafe)

Every authenticated request birdsync sends to `api.inaturalist.org` carries, in its HTTP
`Authorization` header, the bare JWT minted via `GET /users/api_token` from the user's OAuth
2.0 PKCE session (cached in the `0600` credentials file until 5 minutes before its `exp` claim)
or supplied via `INAT_API_TOKEN` or the fallback prompt in either bare or
`{"api_token":"TOKEN"}` JSON framing
([product.oauthPKCE](../../../local/product/auth.md#oauthpkce),
[product.credentialsFromEnvironment](../../../local/product/auth.md#credentialsfromenvironment),
[product.promptForMissingCredentials](../../../local/product/auth.md#promptformissingcredentials),
[product.tokenFraming](../../../local/product/auth.md#tokenframing)).

The local sources specify PKCE login, credential precedence, JWT caching, framing unwrapping,
and 401 guidance
([product.unauthorizedSaysRefreshToken](../../../local/product/auth.md#unauthorizedsaysrefreshtoken));
the Governing source prescribes JWT authorization and fetching JWTs with OAuth tokens.

## ownAccountOnly

**birdsync posts only as the person running it, with their own token**

Composed from: [inatapi.noGroupAccounts](../../../imported/inaturalist.org/inatapi/inatapi.md#nogroupaccounts),
[inatterms.accountHolderResponsible](../../../imported/inaturalist.org/inatterms/inatterms.md#accountholderresponsible),
[decisions.inputIdentityIsTheAccountHolders](../../../decisions/decisions.md#inputidentityistheaccountholders),
[decisions.oauthPKCEAndCredentialStorage](../../../decisions/decisions.md#oauthpkceandcredentialstorage)
Goals: [goals.accountsStaySafe](../../../../goals/goals.md#accountsstaysafe)

Every write birdsync makes to iNaturalist
([product.copiesObservations](../../../local/product/scope.md#copiesobservations)) is
authenticated with a token belonging to the person running it, obtained via public OAuth 2.0
PKCE login or `INAT_API_TOKEN` ([product.oauthPKCE](../../../local/product/auth.md#oauthpkce),
[product.credentialsFromEnvironment](../../../local/product/auth.md#credentialsfromenvironment),
[product.promptForMissingCredentials](../../../local/product/auth.md#promptformissingcredentials));
birdsync ships only its public non-confidential application `client_id` with no secret and no
built-in user account or token.

That satisfies iNaturalist's instruction to "use one of the various OAuth authentication flows"
so each user posts as themselves
([decisions.oauthPKCEAndCredentialStorage](../../../decisions/decisions.md#oauthpkceandcredentialstorage)).
Whether the person running birdsync is the person whose eBird export it reads remains the
account holder's responsibility
([decisions.inputIdentityIsTheAccountHolders](../../../decisions/decisions.md#inputidentityistheaccountholders)).

## authenticateOnlyWhenNecessary

**birdsync sends its token to iNaturalist only on requests that need it**

Composed from: [inatapi.authenticateOnlyWhenNeeded](../../../imported/inaturalist.org/inatapi/inatapi.md#authenticateonlywhenneeded),
[inatterms.duplicatesUndesirable](../../../imported/inaturalist.org/inatterms/inatterms.md#duplicatesundesirable),
[decisions.authenticationIsNecessary](../../../decisions/decisions.md#authenticationisnecessary)
Goals: [goals.communityNotBurdened](../../../../goals/goals.md#communitynotburdened), [goals.accountsStaySafe](../../../../goals/goals.md#accountsstaysafe)

birdsync sends its token to `api.inaturalist.org` only on a write, or on a read whose
unauthenticated answer would omit observations birdsync must see to avoid creating duplicates;
every other request to iNaturalist is sent without it.

The owner ruled in [decisions.authenticationIsNecessary](../../../decisions/decisions.md#authenticationisnecessary)
that the download of existing observations
([product.downloadExistingObservations](../../../local/product/download.md#downloadexistingobservations))
is such a read: without the token it omits private and geoprivacy-obscured observations, each of
which the next run would create again ([product.idempotentRerun](../../../local/product/identity.md#idempotentrerun)).
So the rule is met today with every request authenticated, and needs no exception from iNaturalist.
Media downloads go to the Macaulay Library and are outside it.

## Acceptance criteria

## jwtFromEnvironmentInHeader

**A token from INAT_API_TOKEN is sent unwrapped in the Authorization header**

Covers: [jwtInAuthorizationHeader](#jwtinauthorizationheader), [product.tokenFraming](../../../local/product/auth.md#tokenframing)

With `INAT_API_TOKEN` set to either a bare token or `{"api_token":"TOKEN"}`, every
authenticated request the test server receives carries `TOKEN`, without JSON framing, in its
`Authorization` header.

## jwtFromPromptUnwrapped

**A token entered at the prompt is sent unwrapped in the Authorization header**

Covers: [jwtInAuthorizationHeader](#jwtinauthorizationheader), [product.tokenFraming](../../../local/product/auth.md#tokenframing), [product.promptForMissingCredentials](../../../local/product/auth.md#promptformissingcredentials)

With `INAT_API_TOKEN` unset and either `{"api_token":"TOKEN"}` or a bare `TOKEN` entered at
the prompt, every authenticated request the test server receives carries `TOKEN`, without
JSON framing, in its `Authorization` header.

## userIDFromJWT

**User ID is read from JWT claims when INAT_USER_ID is unset**

Covers: [product.credentialsFromEnvironment](../../../local/product/auth.md#credentialsfromenvironment), [product.promptForMissingCredentials](../../../local/product/auth.md#promptformissingcredentials)

With `INAT_USER_ID` unset and a JWT carrying a `user_id` claim, birdsync extracts that user
ID locally without reading stdin or contacting iNaturalist. With `INAT_USER_ID` set,
`INAT_USER_ID` takes precedence. Only when `INAT_USER_ID` is unset and the token carries no
`user_id` claim does birdsync prompt on stdin, returning an error on EOF.

## credentialsNotLeaked

**Credentials do not appear in logs, errors, or state cache**

Covers: [product.credentialsNeverLogged](../../../local/product/auth.md#credentialsneverlogged), [tech.credentialsNeverExposed](../../../local/tech/safety.md#credentialsneverexposed)

Across valid and malformed `INAT_API_TOKEN` inputs, corrupt `credentials.json` files, OAuth
PKCE/token exchanges, interactive prompt retries, `state.json` persistence, and authenticated
HTTP requests (including 401 and error responses), OAuth access/refresh tokens, authorization
codes, and JWTs never appear in captured log output, returned errors, or `state.json`. This checks
the paths birdsync exercises; it cannot prove absence across unreachable code paths.

## noBuiltInCredentials

**Without the user's token or authorization, birdsync writes nothing**

Covers: [ownAccountOnly](#ownaccountonly)

With `INAT_USER_ID` and `INAT_API_TOKEN` unset, no saved credentials, and either the prompt or
OAuth login aborted without authorization, no credentials file is created and the test server
receives no write request and no request carrying an `Authorization` header.

## writesCarrySuppliedToken

**Every write carries the token the user supplied**

Covers: [ownAccountOnly](#ownaccountonly)

Every write request the test server receives during a run carries, in its `Authorization`
header, exactly the token supplied for that run, and no other.

## oauthPKCELoginStoresCredentials

**PKCE login uses S256 without a secret, mints a JWT, and saves credentials 0600**

Covers: [product.oauthPKCE](../../../local/product/auth.md#oauthpkce), [ownAccountOnly](#ownaccountonly), [jwtInAuthorizationHeader](#jwtinauthorizationheader)

`Login` against an `httptest` server uses `code_challenge_method=S256` matching
`SHA256(code_verifier)`, validates OAuth `state` against CSRF, omits `client_secret`, exchanges
the code at `/oauth/token`, mints a JWT via `GET /users/api_token` with `Authorization: Bearer`,
supports manual URL/code paste fallback when browser launch fails, and writes credentials atomically
to disk with `0600` permissions.

## oauthJWTReusedAndRefreshed

**Cached JWTs are reused until near expiry, refreshed via OAuth, and overridden by INAT_API_TOKEN**

Covers: [product.oauthPKCE](../../../local/product/auth.md#oauthpkce), [product.credentialsFromEnvironment](../../../local/product/auth.md#credentialsfromenvironment)

When saved OAuth credentials contain a JWT with more than 5 minutes before `exp`,
`ResolveCredentials` returns it with zero `/users/api_token` requests; when missing or near
expiry, it mints and saves a new JWT (refreshing or re-authenticating on 401); and when
`INAT_API_TOKEN` is set, it takes precedence without modifying `credentials.json`.

## cliLoginLogoutFlags

**--login and --logout flags manage OAuth sessions while keeping early export checks**

Covers: [product.oauthPKCE](../../../local/product/auth.md#oauthpkce), [product.onePositionalArgument](../../../local/product/cli.md#onepositionalargument), [product.unopenableCsvExitsEarly](../../../local/product/cli.md#unopenablecsvexitsearly)

`birdsync --login` succeeds with zero export arguments, `birdsync --logout` removes saved
credentials idempotently, conflicting flag/arg combinations fail cleanly, zero arguments without
`--login`/`--logout` fails, an unopenable export exits before contacting auth endpoints, and an
unauthenticated sync auto-triggers PKCE login and authenticates `/observations`.

## unauthorizedErrorInstructsRefresh

**API 401 errors instruct the user to run --login or refresh INAT_API_TOKEN**

Covers: [product.unauthorizedSaysRefreshToken](../../../local/product/auth.md#unauthorizedsaysrefreshtoken)

An HTTP 401 response from `inat.Client` returns an error containing `401` and actionable
guidance mentioning `--login` and refreshing `INAT_API_TOKEN`.

## tokenOnlyWhereNeeded

**Only writes and the existing-observation download carry the token**

Covers: [authenticateOnlyWhenNecessary](#authenticateonlywhennecessary)

Of the requests the test server receives during a run, every one carrying an `Authorization`
header is a write or a request of the existing-observation download; any other request carries
none. A new iNaturalist request added to birdsync falls under this check by being made, not by
being listed.

## authenticatedDownloadSeesPrivate

**The authenticated download sees private and obscured observations, so a rerun duplicates none**

Covers: [authenticateOnlyWhenNecessary](#authenticateonlywhennecessary)

Given a test server that returns the user's private and geoprivacy-obscured birdsync-created
observations only to an authenticated request, a second run over the same export creates no
observation.
