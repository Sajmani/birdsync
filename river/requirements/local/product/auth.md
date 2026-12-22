package product

# Product requirements: Authentication

Where credentials come from, and how they are handled. One item per heading, and each item's
first paragraph after its fields is the complete rule. Search `^## ` for the list, or
`## <name>` for one item. Other product requirements are in the other files in this directory,
all one package, `product`.

## oauthPKCE

**OAuth 2.0 PKCE is the primary authentication method, with --login and --logout**

Goals: [goals.birdersKeepOneRecord](../../../goals/goals.md#birderskeeponerecord), [goals.accountsStaySafe](../../../goals/goals.md#accountsstaysafe)

When `INAT_API_TOKEN` is unset, birdsync authenticates via OAuth 2.0 Authorization Code flow with
PKCE `S256` using the embedded public application `client_id` (overridable via
`INAT_OAUTH_CLIENT_ID`) and loopback callback `http://127.0.0.1:8765/callback` (supporting
manual callback URL/code paste when browser launch or loopback binding fails). OAuth tokens and
the minted 24-hour JWT (`GET /users/api_token`) are saved in a dedicated `0600` file under
`$XDG_CONFIG_HOME/birdsync/credentials.json` (`os.UserConfigDir()` fallback); cached JWTs are
reused until 5 minutes before `exp`. `--login` initiates PKCE login directly, and `--logout`
removes saved OAuth credentials
([decisions.oauthPKCEAndCredentialStorage](../../decisions/decisions.md#oauthpkceandcredentialstorage)).

*Rationale: OAuth PKCE removes the daily browser copy-paste friction for personal desktop users
without shipping any client secret or user credential in the binary.*

## credentialsFromEnvironment

**INAT_API_TOKEN overrides saved OAuth credentials; INAT_USER_ID is optional**

Formerly: P-014

Goals: [goals.birdersKeepOneRecord](../../../goals/goals.md#birderskeeponerecord)

When `INAT_API_TOKEN` is set, it takes precedence over saved OAuth credentials and leaves
`credentials.json` untouched; otherwise birdsync uses saved or newly obtained OAuth credentials. If
`INAT_USER_ID` is set, birdsync uses it as the iNaturalist user ID; otherwise it reads the
`user_id` claim directly from the JWT API token without making an extra API request.

*Rationale: keeping `INAT_API_TOKEN` as highest-precedence override supports CI and headless
scripts, while extracting `user_id` locally from the JWT avoids an extra prompt or API call.*

## promptForMissingCredentials

**Unauthenticated runs start OAuth PKCE login or prompt only for missing claims**

Formerly: P-015

Goals: [goals.birdersKeepOneRecord](../../../goals/goals.md#birderskeeponerecord)

When `INAT_API_TOKEN` is unset and no valid saved OAuth session exists, birdsync runs the
interactive OAuth PKCE flow (falling back to a manual callback URL/code prompt on stdin if the
browser or loopback server fails, and returning an error on EOF rather than looping). It prompts
on stdin for the iNaturalist user ID only when `INAT_USER_ID` is unset and the resolved token
carries no `user_id` claim, returning an error on EOF or read error.

## tokenFraming

**Both bare tokens and JSON-framed tokens are accepted**

Formerly: P-016

Goals: [goals.birdersKeepOneRecord](../../../goals/goals.md#birderskeeponerecord)

Both `INAT_API_TOKEN`, interactive fallback token prompts, and `/users/api_token` responses
accept either a bare token or the `{"api_token":"TOKEN"}` JSON object served by
`https://www.inaturalist.org/users/api_token`, unwrapping the JSON framing before sending the
token in the `Authorization` header.

*Rationale: users copy `{"api_token":"TOKEN"}` directly from the browser page or export the
bare token in shell scripts, and `/users/api_token` returns that JSON wrapper.*

## unauthorizedSaysRefreshToken

**A 401 tells the user how to re-authenticate or refresh their token**

Formerly: P-017

Goals: [goals.birdersKeepOneRecord](../../../goals/goals.md#birderskeeponerecord)

A 401 from the API reports that the token expired or is invalid and tells the user to run
`birdsync --login` or refresh `INAT_API_TOKEN` from `https://www.inaturalist.org/users/api_token`,
rather than returning a bare HTTP status.

*Rationale: JWTs expire every 24 hours, so a 401 typically means re-running `--login` or
refreshing the environment token.*

## credentialsNeverLogged

**Credentials are never written to the log**

Formerly: P-018

Goals: [goals.accountsStaySafe](../../../goals/goals.md#accountsstaysafe)

Credentials are never written to the log.
