# birdsync
Birdsync syncs eBird observations, photos, and sounds to iNaturalist.

# Requirements

You must download your data from eBird using
https://ebird.org/downloadMyData.
You can pass the downloaded `.zip` file directly to birdsync, unzip it and pass the `MyEBirdData.csv` file inside, or pass a folder such as `~/Downloads` (birdsync automatically finds the newest `ebird_*.zip`, `MyEBirdData*.csv`, or extracted subfolder containing `MyEBirdData.csv` and reads `.zip` files in memory without extracting to disk).

To run birdsync, you'll need the Go language toolchain.
Download it from http://go.dev.

Birdsync is a command line program.
On Macs you can run commands using Terminal.

# Install and run birdsync

Install or update `birdsync` to the latest version using
```
go install github.com/Sajmani/birdsync@latest
```
By default, Go installs binaries in the directory `$HOME/go/bin`.
[Customize this location](https://pkg.go.dev/cmd/go#hdr-Compile_and_install_packages_and_dependencies) by setting the `GOBIN` environment variable.

Run `birdsync` from the command line, specifying your download folder (`~/Downloads`), downloaded eBird `.zip` file, or `MyEBirdData.csv` file:
```
$HOME/go/bin/birdsync ~/Downloads
```
Consider running a "dry run" to test what birdsync would do without actually touching your iNaturalist observations:
```
$HOME/go/bin/birdsync --dryrun ~/Downloads
```
Look for log lines starting with "DRYRUN" to see what observations birdsync will create and which media files it will copy. The dry run prints out the full observation data structure and so can be quite verbose.

On your first run (or whenever you run `birdsync --login`), `birdsync` opens iNaturalist in your
browser using OAuth 2.0 with PKCE so you can authorize `birdsync` to read and write your personal
iNaturalist observations. If opening the browser fails or you are running over SSH, `birdsync` prints
the authorization URL and lets you paste the callback URL or authorization code into the terminal.
Your OAuth session and cached 24-hour JWT are saved with `0600` permissions in
`$XDG_CONFIG_HOME/birdsync/credentials.json` (`os.UserConfigDir()/birdsync/credentials.json`
by default), and `birdsync` automatically mints a fresh 24-hour JWT whenever the cached one nears
expiration. Use `birdsync --logout` to delete saved credentials.

For scripts or headless environments, you can still provide an iNaturalist [API token](https://www.inaturalist.org/users/api_token)
directly via `INAT_API_TOKEN` (either the bare token or the full `{"api_token":"TOKEN"}` JSON;
takes precedence over saved OAuth credentials and leaves `credentials.json` untouched), remembering to
refresh it every 24 hours:
```
export INAT_API_TOKEN='{"api_token":"TOKEN"}'
```
Setting `INAT_USER_ID` is optional; if set, birdsync uses it instead of the numeric user ID embedded in the JWT.
Birdsync provides command-line flags to customize its behavior:
* `-login`
        Authenticate with iNaturalist via OAuth 2.0 PKCE and save credentials locally (can be run without an export file to log in, or with an export file to re-authenticate before syncing).
* `-logout`
        Remove saved iNaturalist OAuth credentials (takes no export file).
*  `-after 2006-01-02`
        Sync only observations observed after the provided date and time (formatted as "2006-01-02 15:04:05"). The time can be omitted (2006-01-02).
* `-before 2006-01-02`
        Sync only observations observed before the provided date and time (formatted as "2006-01-02 15:04:05"). The time can be omitted (2006-01-02).
* `-dryrun`
        Don't actually sync any observations, just log what birdsync would do
* `-verifiable` (**default `true`**)
        Sync only observations that include Macaulay Catalog Numbers (photos or sound), as iNaturalist requres media to consider an observation verifiable.
        This is on by default, so by default birdsync will _not_ sync observations
        that have no photos or sounds. To sync those observations too, pass `--verifiable=false`.
* `-fuzzy`
        Don't create a birdsync observation if an observation without a complete birdsync sync key already exists for the same bird on the same date (matching on common name, full scientific name, or binomial `Genus species` stem so subspecies and eBird subspecific groups match the parent species). This fuzzy matching is useful when you've entered the same observation manually into both eBird and iNaturalist, but it may skip legitimate uploads if you saw the same species (or two subspecies of it) twice on the same day.
* `-positional_accuracy_meters` (default `1000`)
        Positional accuracy in meters of the iNaturalist observations created by birdsync.
        Since the latitude and longitude of birdsync observations is set to the checklist location,
        this may be distant from the actual location where individual birds were observed.
        Birdsync uses default positional accuracy of 1000 meters; use this flag to adjust it.
* `-full`
        Ignore the local sync state cache watermark and download all iNaturalist observations (useful to reconcile observations deleted on iNaturalist).
* `-state`
        Path to the local sync state cache file (defaults to `$XDG_STATE_HOME/birdsync/state.json` when `XDG_STATE_HOME` is set, otherwise `os.UserCacheDir()/birdsync/state.json`; pass `-state=""` to disable caching).
* `-debug`
        Log verbosely. Useful for seeing exactly why each eBird observation was skipped.

Boolean flags must be turned off using `=`: `--verifiable=false` works, but `--verifiable false`
fails with a usage error, because `false` is read as a positional argument rather than as the
flag's value.

On the command line, flags must be listed _before_ your `MyEBirdData.csv` file:
```
$HOME/go/bin/birdsync --fuzzy --after 2025-07-01 MyEBirdData.csv
```

Birdsync exits with an error if `--after` is later than `--before`, since that combination
can't match any records.

## What birdsync prints when it finishes

Birdsync ends each run with a summary of what it did, for example:
```
Finished processing 12043 eBird observations
Skipped 11890 previously uploaded by birdsync
Skipped 96 unverifiable eBird observations
Created 57 new iNaturalist observations
Updated 57 iNaturalist observations
Uploaded 61 photos to iNaturalist
Uploaded 4 sounds to iNaturalist
```
The skip counts for `--fuzzy`, `--after`, `--before`, and `--verifiable` are only printed when
those flags are in effect. A "Skipped N eBird observations with unparseable fields" line
appears if any rows had a date, time, or coordinate birdsync couldn't read; those rows are
skipped and the rest of the run continues. A final "Failed to upload N media assets" line appears if any
media downloads or uploads failed; those failures are logged but don't stop the run. If a very
large sync reaches birdsync's 9,000-request daily iNaturalist API budget (leaving a margin below
iNaturalist's 10,000-requests-per-day guideline), birdsync stops cleanly before starting the next
observation and prints a reminder to re-run in 24 hours; the next run skips everything already
uploaded and picks up where it left off.

Under `--dryrun` every line that would report work says "Would" instead: "Would create N",
"Would update N", and a single "Would upload N media assets to iNaturalist". A dry run
doesn't download anything, and a Macaulay Library asset ID doesn't say whether it refers to
a photo or a sound, so a dry run can't split that count into photos and sounds.

## Checking the results

Once birdsync has finished running, you should check the observations it created:
- If iNaturalist doesn't recognize the scientific name provided by eBird, the observation species name will say "Unknown". Fix this by editing the observation in iNaturalist.
- If the iNaturalist observation has no photos or sounds, either because none were in eBird or because birdsync failed to copy them, then the observation will be marked "Casual". Fix this by uploading media for these observations or deleting them. Note that birdsync skips observations without media by default (`--verifiable` defaults to true), so this mostly happens when a media upload failed. iNaturalist rejects sound files larger than 50 MB; in these cases you will need to add a smaller file to the observation.

When a sound file exceeds iNaturalist's 50 MB upload limit — caught before downloading or uploading — or when iNaturalist refuses a file outright (such as an unsupported format), birdsync logs a clear error, records the asset in the observation description as `Macaulay Library Asset (upload failed permanently; delete this line from the description to retry):`, and doesn't try again, since re-downloading a large file on every run would achieve nothing. It reports the asset on each run so you know it needs attention.

# How birdsync works

Given (`iNaturalist user name`, `eBird CSV file`):
- Download that user's existing iNaturalist observations into memory (using the local state cache and `updated_since` on repeat unwindowed runs unless `--full` or `--state=""` is set).
  If `--after` or `--before` are set, only observations in that date range are downloaded.
  The download is not restricted by taxon: an observation whose eBird name iNaturalist
  couldn't resolve has no taxon, and filtering those out made birdsync unable to see
  observations it had created, so it created them again.
- Index these iNaturalist observations by ([eBird submission ID](https://www.inaturalist.org/observation_fields/6033), [eBird scientific name](https://www.inaturalist.org/observation_fields/20215)), and also by (`eBird submission ID`, Macaulay Library asset ID) from their descriptions so annual eBird taxonomy renames don't create duplicates for observations that carry media
- Index any non-birdsync observations by date for fuzzy matching, under their
  common name, their scientific name, and (when it names a single species or subspecies) their
  binomial `Genus species` stem
- For each eBird observation in `eBird CSV file`, in this order:
  - If `--after` is set, skip any eBird observations before that date
  - If `--before` is set, skip any eBird observations after that date
  - Skip any eBird observations that have already been uploaded
    - If photos or sounds have been added to eBird since the last sync, upload them to iNaturalist
      and append their URLs to the observation description
    - If photos or sounds have been _removed_ from eBird since the last sync, log the difference
      but leave the iNaturalist observation alone
  - If `--fuzzy` is set, skip any eBird observations for the same bird and day as a non-birdsync observation
  - If `--verifiable` is set (the default), skip any eBird observations lacking photos or sounds
  - Create a new iNaturalist observation from the eBird observation
  - For each [Macaulay Library](https://www.macaulaylibrary.org/) catalog ID for this eBird observation:
    - Download the photo or sound from the Macaulay Library.
      Photos are fetched at 2400px; sounds are fetched as MP3.
      Asset IDs don't say whether they're a photo or a sound, so birdsync tries the photo
      URL first and falls back to the sound URL.
    - Upload the photo or sound to iNaturalist, associated with the new observation.
      Media is uploaded under the filename `ML<asset ID>.jpg` or `ML<asset ID>.mp3`, so you
      can trace any file in iNaturalist back to its Macaulay Library asset.

## What birdsync writes to iNaturalist

Each observation birdsync creates is marked as wild (not captive), with the checklist's
latitude and longitude, a non-exact location, and the positional accuracy set by
`--positional_accuracy_meters`. The species guess is the eBird scientific name, and the
observation date/time is taken from the eBird `Date` and `Time` columns.

Birdsync copies these eBird columns into iNaturalist [observation fields](https://www.inaturalist.org/observation_fields):

| eBird column | iNaturalist observation field |
| --- | --- |
| Count | [Count](https://www.inaturalist.org/observation_fields/1) |
| Common Name | [Common Name](https://www.inaturalist.org/observation_fields/256) |
| Location | [Location](https://www.inaturalist.org/observation_fields/157) |
| County | [County](https://www.inaturalist.org/observation_fields/245) |
| State/Province | [State or Province](https://www.inaturalist.org/observation_fields/7739) |
| Number of Observers | [Number of Observers](https://www.inaturalist.org/observation_fields/2527) |
| Submission ID | [eBird Checklist](https://www.inaturalist.org/observation_fields/6033) |
| Scientific Name | [eBird Scientific Name](https://www.inaturalist.org/observation_fields/20215) |

The last two fields are what birdsync uses to recognize its own observations on later runs,
so don't remove them if you want re-syncing to work. Birdsync deliberately doesn't rely on the
iNaturalist taxon for this, because the taxon may be corrected by you or the community
after upload.

The observation description contains a note that birdsync created it, the eBird observation
details and checklist comments (when present), the checklist URL, the eBird protocol, and one
`Macaulay Library Asset:` line per uploaded photo or sound.

# Limitations

Birdsync only works in the eBird → iNaturalist direction because (as far as I can tell) the [eBird API](https://support.ebird.org/en/support/solutions/articles/48000838205-download-ebird-data#API) doesn't support reading or writing personal checklists, only reading "limited, recent and summary outputs of eBird data".

Birdsync cannot detect whether iNaturalist observations that you've created manually are duplicates of those in your eBird checklists unless you mark your existing iNaturalist observations with the [eBird submission ID](https://www.inaturalist.org/observation_fields/6033) and [eBird scientific name](https://www.inaturalist.org/observation_fields/20215) observation fields. The `--fuzzy` matching feature provides a convenient way to avoid creating duplicates (including when an observation was refined to a subspecies on iNaturalist or entered as a subspecific group on eBird), but it may also suppress creating legitimate observations if you happened to see the same species — or two subspecies of it — twice on the same day and entered one into iNaturalist manually.

`--fuzzy` compares against every observation in your account, not only birds, since
birdsync downloads them all. It ignores iNaturalist observations that have no taxon name, so
an unidentified observation won't suppress your eBird records for that day. It compares
against any observation lacking a complete birdsync sync key, which includes observations
created by older versions of birdsync that set the checklist ID but not the scientific
name.

Media re-syncing is one-way and additive. If you add photos or sounds to an eBird checklist
after a sync, the next run uploads them. If you remove media from eBird, or if the assets listed
in the iNaturalist description don't match the media actually attached to the observation,
birdsync reports the discrepancy but does not fix it.

Restricting a run with `--after` or `--before` also restricts which existing iNaturalist
observations get downloaded. Duplicate detection and fuzzy matching therefore only consider
observations inside that date window.

# Being a good iNaturalist citizen

Syncing puts observations into your account in bulk, and iNaturalist's
[community guidelines](https://www.inaturalist.org/pages/community+guidelines) place the
responsibility for them on you, not on this tool. Two things are worth knowing:

- **Look at what was created, and answer comments.** The guidelines single out accounts that
  add "a lot of content very quickly" and then don't "respond to comments and messages". If
  an identifier questions one of your synced observations, that's a person spending their
  time on your record. When they correct an identification, consider updating the original
  eBird checklist too.
- **Sync only observations worth identifying.** `--verifiable` defaults to true so that
  birdsync skips records with no photo or sound. An observation with no media gives an
  identifier nothing to work with, so turning this off adds work for other people and gets
  you "Casual" records in return.

Observations birdsync creates are identifiable as such: the description says so, and the
*eBird Submission ID* and *eBird Scientific Name* observation fields are set. Identifiers who
prefer not to work on synced records can filter on those fields.

# Tools

The `tools` directory contains `dump`, a small read-only program that downloads your
observations and prints them as JSON. It is a separate `main` package, so
`go install github.com/Sajmani/birdsync@latest` does not install it; run it from a clone
with `go run ./tools/dump`. It uses the same OAuth credentials, `INAT_API_TOKEN`, and
optional `INAT_USER_ID` resolution as birdsync.

Nothing in `tools` can modify your account. Earlier versions shipped tools that deleted
and updated observations — `dedupe`, `purge`, `position`, `repair`, `poke` — and those
have been removed; they were one-time cleanups for bugs that are now fixed. If you need
one, it is in the git history.

# Development

Run the tests with:
```
go test ./...
```
The tests use fake eBird and iNaturalist clients and local HTTP test servers, so they don't
touch the network or your real observations.

[CONTRIBUTING.md](CONTRIBUTING.md) covers the contributor workflow,
[docs/arch.md](docs/arch.md) describes how the code is put together, and [river/](river/) holds
the requirements and acceptance criteria, kept with [River](.agents/skills/river/SKILL.md), which
describes how changes are specified, checked, and implemented.
