package decisions

# Decisions

How each conflict and judgment about birdsync's requirements was settled, oldest first. Content
is append-only: entries are appended at the end and their substance is never rewritten. By hand,
only `Status:` changes when an entry is superseded, amended, or reaffirmed; `river upgrade` may
migrate fields across major River versions. Search `^## ` for the list, `## <name>` for one
entry, and `^Affects:.*<name>` for what touches a requirement.

The first twelve entries were migrated on 2026-11-03 from specman's decision log, where they
were `CR-001` to `CR-012` (`Formerly:` gives the old ID). Each is condensed here and links to
the full original at commit `dc25e3b`. Where the original entry names no decider, `Decided
by:` says so. Decisions drafted for the owner but not yet made are not entered here. They
wait in [`../proposals.md`](../../../proposals.md) until the owner decides them.

---

## dryRunCountersRelabeled

**Under --dryrun the summary labels the observation counters as hypothetical**

Date: 2026-08-09

Decided by: Sajmani

Status: accepted

Affects: [product.dryRunCounterLabels](../local/product/reporting.md#dryruncounterlabels), [tech.honestDryRunCounters](../local/tech/safety.md#honestdryruncounters)

Formerly: CR-001

### Decided

Option A of three: under `--dryrun` the summary reads `Would create N` and `Would update N`.
The count stays, because it is useful, but the label no longer claims the work happened.
Recorded as [product.dryRunCounterLabels](../local/product/reporting.md#dryruncounterlabels). [tech.honestDryRunCounters](../local/tech/safety.md#honestdryruncounters) stands unamended. The alternatives were to narrow [tech.honestDryRunCounters](../local/tech/safety.md#honestdryruncounters) to the
media counters, or to document the false summary.

Migrated from specman's decision log; the full entry, with the evidence and the options considered, is [CR-001 at `dc25e3b`](https://github.com/Sajmani/birdsync/blob/dc25e3b6756bd59c2de931e6d080d47318617da4/spec/decisions.md#cr-001--a-dry-run-reports-observations-it-did-not-create).

---

## libraryPackagesReturnErrors

**The ebird and inat packages return errors instead of calling log.Fatal**

Date: 2026-08-09

Decided by: Sajmani

Status: accepted

Affects: [tech.noLogFatalInLibraries](../local/tech/style.md#nologfatalinlibraries)

Formerly: CR-002

### Decided

Option A: fix both `ebird.Records` and `inat.DownloadObservations`. The second gains an
`error` return and its callers in `tools/` are updated. They are verified by compilation and
review only, since the tools may not be run. Scoping [tech.noLogFatalInLibraries](../local/tech/style.md#nologfatalinlibraries) to new code was rejected, because a
check cannot tell new code from old.

Migrated from specman's decision log; the full entry, with the evidence and the options considered, is [CR-002 at `dc25e3b`](https://github.com/Sajmani/birdsync/blob/dc25e3b6756bd59c2de931e6d080d47318617da4/spec/decisions.md#cr-002--logfatal-in-packages-required-to-return-errors).

---

## noTaxonFilterOnDownload

**The download of existing observations is not filtered by taxon**

Date: 2026-08-09

Decided by: Sajmani

Status: accepted

Affects: [product.avesOnlyDownload](../local/product/download.md#avesonlydownload), [product.noTaxonFilter](../local/product/download.md#notaxonfilter), [product.idempotentRerun](../local/product/identity.md#idempotentrerun)

Formerly: CR-003

### Decided

Option B: drop the `iconic_taxa[]=Aves` filter and download all of the user's observations.
An observation whose eBird name iNaturalist cannot resolve has no iconic taxon, so a filtered
download misses it and the next run duplicates it ([product.idempotentRerun](../local/product/identity.md#idempotentrerun)). [product.avesOnlyDownload](../local/product/download.md#avesonlydownload) is withdrawn and replaced
by [product.noTaxonFilter](../local/product/download.md#notaxonfilter). The owner rejected a second query for untaxoned observations, because an
unfiltered query re-fetches every `Aves` observation anyway. The extra download volume is
knowingly re-accepted. A side effect is that `--fuzzy` now matches observations of any taxon.

Migrated from specman's decision log; the full entry, with the evidence and the options considered, is [CR-003 at `dc25e3b`](https://github.com/Sajmani/birdsync/blob/dc25e3b6756bd59c2de931e6d080d47318617da4/spec/decisions.md#cr-003--aves-only-download-can-defeat-duplicate-detection).

---

## fuzzyDocsCorrected

**The README and flag help describe --fuzzy as matching observations without a complete sync key**

Date: 2026-08-09

Decided by: Sajmani

Status: accepted; reaffirmed by fuzzySpeciesBinomial

Affects: [product.fuzzyMatching](../local/product/filtering.md#fuzzymatching), [product.incompleteKeyNotRecognized](../local/product/identity.md#incompletekeynotrecognized)

Formerly: CR-004

### Decided

Option A: correct the documentation to match the code. The alternative was to exclude
partially keyed observations from the fuzzy index, which would have created duplicates.
Documentation only.

Migrated from specman's decision log; the full entry, with the evidence and the options considered, is [CR-004 at `dc25e3b`](https://github.com/Sajmani/birdsync/blob/dc25e3b6756bd59c2de931e6d080d47318617da4/spec/decisions.md#cr-004----fuzzy-is-documented-as-matching-non-birdsync-observations).

---

## badRecordsSkippedNotFatal

**A record with an unparseable date, time, latitude, or longitude is skipped and counted, not fatal**

Date: 2026-08-09

Decided by: Sajmani

Status: accepted

Affects: [product.malformedRecordAborts](../local/product/failures.md#malformedrecordaborts), [product.badRecordsSkipped](../local/product/failures.md#badrecordsskipped), [product.writeFailureAborts](../local/product/failures.md#writefailureaborts)

Formerly: CR-005

### Decided

Option A: skip, log with its CSV line, and count the record, reporting the count in the
summary when non-zero. Recorded as [product.badRecordsSkipped](../local/product/failures.md#badrecordsskipped). [product.malformedRecordAborts](../local/product/failures.md#malformedrecordaborts) is withdrawn. [product.writeFailureAborts](../local/product/failures.md#writefailureaborts) is unchanged: a failed
create or update still aborts the run.

Migrated from specman's decision log; the full entry, with the evidence and the options considered, is [CR-005 at `dc25e3b`](https://github.com/Sajmani/birdsync/blob/dc25e3b6756bd59c2de931e6d080d47318617da4/spec/decisions.md#cr-005--record-level-parse-failures-abort-the-run).

---

## canonicalFileExtensions

**Uploaded file extensions come from a fixed map of content types, not the system mime database**

Date: 2026-08-09

Decided by: Sajmani

Status: accepted

Affects: [product.mediaFilename](../local/product/media.md#mediafilename), [tech.platformIndependent](../local/tech/deps.md#platformindependent)

Formerly: CR-006

### Decided

Option A: map known content types to canonical extensions. [product.mediaFilename](../local/product/media.md#mediafilename) was amended to name the
mapping, which makes the filename the same on every platform ([tech.platformIndependent](../local/tech/deps.md#platformindependent)). Confirmed against the
live service for photos. The sound path was accepted as a low residual risk.

Migrated from specman's decision log; the full entry, with the evidence and the options considered, is [CR-006 at `dc25e3b`](https://github.com/Sajmani/birdsync/blob/dc25e3b6756bd59c2de931e6d080d47318617da4/spec/decisions.md#cr-006--uploaded-file-extensions-varied-by-machine).

---

## descriptionListsOnlyUploaded

**The description lists only assets that actually uploaded**

Date: 2026-08-09

Decided by: Sajmani (presumed: the original entry does not name who decided; to be confirmed)

Status: accepted; decider confirmed by decidersConfirmed

Affects: [product.descriptionContents](../local/product/observations.md#descriptioncontents), [product.additiveMediaResync](../local/product/media.md#additivemediaresync), [product.mediaFailuresTolerated](../local/product/media.md#mediafailurestolerated), [tech.honestDryRunCounters](../local/tech/safety.md#honestdryruncounters)

Formerly: CR-007

### Decided

Option A: build the description from the assets that uploaded, so a failed asset stays
absent and the next run retries it ([product.additiveMediaResync](../local/product/media.md#additivemediaresync)). If none uploaded, the observation is not updated
and not counted as updated ([tech.honestDryRunCounters](../local/tech/safety.md#honestdryruncounters)).

Migrated from specman's decision log; the full entry, with the evidence and the options considered, is [CR-007 at `dc25e3b`](https://github.com/Sajmani/birdsync/blob/dc25e3b6756bd59c2de931e6d080d47318617da4/spec/decisions.md#cr-007--a-failed-media-upload-leaves-its-url-in-the-description).

---

## permanentFailuresRecorded

**A permanent upload failure is recorded in the description and not retried; API errors carry the response body**

Date: 2026-08-09

Decided by: Sajmani

Status: accepted

Affects: [product.permanentUploadFailureRecorded](../local/product/failures.md#permanentuploadfailurerecorded), [product.permanentFailuresReported](../local/product/failures.md#permanentfailuresreported), [tech.errorsIncludeBody](../local/tech/etiquette.md#errorsincludebody)

Formerly: CR-008

### Decided

Option B, plus the error-message fix from option A. A 4xx response other than 401, 408, or
429 is permanent: it is recorded in the description with retry instructions and reported each
run ([product.permanentUploadFailureRecorded](../local/product/failures.md#permanentuploadfailurerecorded), [product.permanentFailuresReported](../local/product/failures.md#permanentfailuresreported)). Anything else is transient. Error messages include the response body,
minus HTML ([tech.errorsIncludeBody](../local/tech/etiquette.md#errorsincludebody)). Download failures stay transient, which is a known limit.

Migrated from specman's decision log; the full entry, with the evidence and the options considered, is [CR-008 at `dc25e3b`](https://github.com/Sajmani/birdsync/blob/dc25e3b6756bd59c2de931e6d080d47318617da4/spec/decisions.md#cr-008--a-permanently-rejected-asset-was-retried-forever).

---

## extensionMapFromCDN

**The extension map is keyed on content types verified against the CDN, and an unrecognized type falls back by endpoint**

Date: 2026-08-09

Decided by: Sajmani (presumed: the original entry does not name who decided; to be confirmed)

Status: accepted; decider confirmed by decidersConfirmed

Affects: [product.mediaFormats](../local/product/media.md#mediaformats), [product.mediaFilename](../local/product/media.md#mediafilename), [tech.platformIndependent](../local/tech/deps.md#platformindependent)

Formerly: CR-009

### Decided

The Macaulay Library CDN serves sounds as `audio/mpeg3`, which the system mime database does
not know, so every sound download failed. The map is now keyed on content types verified
against the CDN. An unknown type falls back to what the endpoint implies, and the system mime
database is no longer consulted.

Migrated from specman's decision log; the full entry, with the evidence and the options considered, is [CR-009 at `dc25e3b`](https://github.com/Sajmani/birdsync/blob/dc25e3b6756bd59c2de931e6d080d47318617da4/spec/decisions.md#cr-009--no-sound-file-could-be-downloaded-at-all).

---

## ownMediaAssumption

**birdsync relies on an eBird export listing only the user's own Macaulay Library assets**

Date: 2026-08-09

Decided by: Sajmani

Status: amended by inputIdentityIsTheAccountHolders

Affects: [mlterms.noOthersMediaWithoutPermission](../imported/ebird.org/mlterms/mlterms.md#noothersmediawithoutpermission), [mlterms.downloadOwnMedia](../imported/ebird.org/mlterms/mlterms.md#downloadownmedia)

Formerly: CR-010

Reopen: on a counter-example; no review date was set

### Decided

Closed as an accepted assumption, documented rather than enforced. Sampling the
maintainer's export found no asset belonging to another contributor, and [mlterms.mediaOwnedByUploader](../imported/ebird.org/mlterms/mlterms.md#mediaownedbyuploader)
explains why. Reopen on a counter-example: an asset in someone's export whose
`userDisplayName` is not theirs. Checking ownership through the Macaulay search API stays in
reserve.

Migrated from specman's decision log; the full entry, with the evidence and the options considered, is [CR-010 at `dc25e3b`](https://github.com/Sajmani/birdsync/blob/dc25e3b6756bd59c2de931e6d080d47318617da4/spec/decisions.md#cr-010--birdsync-cannot-tell-whose-media-it-is-downloading).

---

## pageByIDAbove

**The observation download pages by id_above with an ascending id sort**

Date: 2026-08-09

Decided by: Sajmani (presumed: the original entry does not name who decided; to be confirmed)

Status: accepted; decider confirmed by decidersConfirmed

Affects: [product.largeAccounts](../local/product/download.md#largeaccounts), [tech.idAbovePaging](../local/tech/etiquette.md#idabovepaging), [product.downloadExistingObservations](../local/product/download.md#downloadexistingobservations), [product.noTaxonFilter](../local/product/download.md#notaxonfilter)

Formerly: CR-011

### Decided

Option A: page by `id_above`, as [inatapi.idAbovePastTenThousand](../imported/inaturalist.org/inatapi/inatapi.md#idabovepasttenthousand) recommends, and stop on a short page. The
client requires the cursor to advance on every page. This removes the 10,000-result ceiling
behind issue #5 rather than moving it. Restoring an `Aves` plus `unknown` filter stays open as
a pure bandwidth question.

Migrated from specman's decision log; the full entry, with the evidence and the options considered, is [CR-011 at `dc25e3b`](https://github.com/Sajmani/birdsync/blob/dc25e3b6756bd59c2de931e6d080d47318617da4/spec/decisions.md#cr-011--the-download-cannot-page-past-10000-results).

---

## notMachineGeneratedContent

**birdsync is not machine generated content under iNaturalist's guidelines**

Date: 2026-08-09

Decided by: Sajmani (presumed: the original entry does not name who decided; to be confirmed)

Status: accepted; decider confirmed by decidersConfirmed

Affects: [inatterms.noMachineGeneratedContent](../imported/inaturalist.org/inatterms/inatterms.md#nomachinegeneratedcontent), [inatterms.dontBehaveLikeMachine](../imported/inaturalist.org/inatterms/inatterms.md#dontbehavelikemachine), [product.documentCommunityObligations](../local/product/community.md#documentcommunityobligations), [product.documentSyncedObservationsIdentifiable](../local/product/community.md#documentsyncedobservationsidentifiable)

Formerly: CR-012

### Decided

Resolved on the rule's own text: the vendored machine-generated-content definition permits a
machine "to facilitate posting this content" where a human decided each observation, and
gives a script posting from the user's own curated data as an acceptable example. The volume
concern a forum moderator raised stands, and became [product.documentCommunityObligations](../local/product/community.md#documentcommunityobligations) and [product.documentSyncedObservationsIdentifiable](../local/product/community.md#documentsyncedobservationsidentifiable). It is also recorded
in [product.verifiableDefaultOn](../local/product/filtering.md#verifiabledefaulton)'s rationale, so that the `--verifiable` default is not flipped for convenience.

Migrated from specman's decision log; the full entry, with the evidence and the options considered, is [CR-012 at `dc25e3b`](https://github.com/Sajmani/birdsync/blob/dc25e3b6756bd59c2de931e6d080d47318617da4/spec/decisions.md#cr-012--is-birdsync-machine-generated-content).

---

## authenticationIsNecessary

**Every request birdsync makes to iNaturalist needs authentication, so authenticating each one meets iNaturalist's rule to authenticate only when necessary**

Date: 2026-11-04

Decided by: Sajmani

Status: accepted

Affects: [inatapi.authenticateOnlyWhenNeeded](../imported/inaturalist.org/inatapi/inatapi.md#authenticateonlywhenneeded), [product.downloadExistingObservations](../local/product/download.md#downloadexistingobservations), [product.idempotentRerun](../local/product/identity.md#idempotentrerun)

### Decided

No exception from iNaturalist is needed, and no gap is accepted. birdsync's writes need the
token by definition. Its one read, the download of the user's existing observations, needs it
too: an unauthenticated download omits private and geoprivacy-obscured observations, and every
one it omits is created again on the next run. Preventing those duplicates is necessary to meet
[product.idempotentRerun](../local/product/identity.md#idempotentrerun) and
[inatterms.duplicatesUndesirable](../imported/inaturalist.org/inatterms/inatterms.md#duplicatesundesirable),
so authentication is required, which is the case the rule allows. The owner's words: "Preventing
creation of duplicate observations, even private or obscured, seems necessary to meet other
requirements, so I don't see why this requires an exception."

Media downloads go to the Macaulay Library, not iNaturalist, and are outside this rule. A future
iNaturalist request that does not need the token should be sent without it.

---

## inputIdentityIsTheAccountHolders

**birdsync cannot tell whether the export and the iNaturalist account belong to the same person; that is the account holder's responsibility, not a gap**

Date: 2026-11-04

Decided by: Sajmani

Status: accepted

Amends: ownMediaAssumption

Affects: [mlterms.noOthersMediaWithoutPermission](../imported/ebird.org/mlterms/mlterms.md#noothersmediawithoutpermission), [inatterms.accountHolderResponsible](../imported/inaturalist.org/inatterms/inatterms.md#accountholderresponsible), [inatterms.contributorKeepsRights](../imported/inaturalist.org/inatterms/inatterms.md#contributorkeepsrights)

### Decided

Nothing stops a user from running birdsync on someone else's eBird export and uploading that
person's observations and media to their own iNaturalist account. birdsync automates uploads but
has no way to check that the input CSV and the iNaturalist account represent the same human, and
checking is technically infeasible. A user can already do the same by hand without birdsync.

So [ownMediaAssumption](#ownmediaassumption) is not an accepted gap against
[mlterms.noOthersMediaWithoutPermission](../imported/ebird.org/mlterms/mlterms.md#noothersmediawithoutpermission)
and needs no review date. The obligation rests with the person running birdsync, as
[inatterms.accountHolderResponsible](../imported/inaturalist.org/inatterms/inatterms.md#accountholderresponsible)
already says of everything done under an account. The assumption stands as recorded, extended
from "the export lists only the user's own assets" to "the export is the user's own", and still
reopens on a counter-example in which birdsync itself could have told.

---

## mutatingToolsDeleted

**The mutating programs in tools/ were deleted, and the rule that nobody may run them was withdrawn**

Date: 2026-08-09

Decided by: Sajmani

Status: accepted

Affects: [tech.neverRunMutatingTools](../local/tech/safety.md#neverrunmutatingtools), [tech.toolsReadOnly](../local/tech/safety.md#toolsreadonly), [tech.neverRunTools](../local/tech/safety.md#neverruntools)

Formerly: T-011 withdrawal note

### Decided

The mutating tools were deleted rather than governed by a rule nobody could check, in commit
[`cca3255`](https://github.com/Sajmani/birdsync/commit/cca3255) ("Delete the mutating tools; enforce that tools/ stays read-only").
[tech.toolsReadOnly](../local/tech/safety.md#toolsreadonly) and [tech.neverRunTools](../local/tech/safety.md#neverruntools) replace [tech.neverRunMutatingTools](../local/tech/safety.md#neverrunmutatingtools). specman recorded
the withdrawal only as a `Status:` line on `T-011`; this entry was written on 2026-11-04, when
the owner confirmed it, and is dated by the commit that made the change.

---

## localTechAboveProduct

**Within the Local tier, tech outranks product**

Date: 2026-11-04

Decided by: Sajmani

Status: accepted

Affects: [precedence](../precedence/precedence.md)

### Decided

Confirmed as drafted at adoption: `tech` ranks above `product` in `precedence.md`, because
birdsync's safety invariants outrank convenience. specman's manifest ranked nothing within
Local.

---

## decidersConfirmed

**The owner decided the four migrated decisions whose specman entries named no decider**

Date: 2026-11-04

Decided by: Sajmani

Status: accepted

Affects: none; it confirms the record of [descriptionListsOnlyUploaded](#descriptionlistsonlyuploaded), [extensionMapFromCDN](#extensionmapfromcdn), [pageByIDAbove](#pagebyidabove), and [notMachineGeneratedContent](#notmachinegeneratedcontent)

### Decided

Their `Decided by:` lines said "presumed"; the owner confirmed on 2026-11-04 that he decided
each. Those entries are otherwise unchanged, as `decisions.md` is append-only.

---

## uuidAdopted

**github.com/google/uuid is adopted as an Advisory source for its license**

Date: 2026-11-04

Decided by: Sajmani

Status: accepted

Affects: [tech.oneExternalDependency](../local/tech/deps.md#oneexternaldependency)

### Decided

Adopted as drafted at discovery: the module's three-clause BSD-style license, read from the
module at v1.6.0, is recorded in `imports.md` as Advisory. birdsync redistributes no binaries,
so the notice obligation does not arise today.

---

## restatementsComposed

**Local requirements that only restated an imported rule are withdrawn; composition derives them instead**

Date: 2026-11-05

Decided by: Sajmani

Status: accepted

Affects: [tech.maxPageSize](../local/tech/etiquette.md#maxpagesize), [tech.requestPacing](../local/tech/etiquette.md#requestpacing), [tech.idAbovePaging](../local/tech/etiquette.md#idabovepaging), [tech.userAgent](../local/tech/etiquette.md#useragent), [product.documentCommunityObligations](../local/product/community.md#documentcommunityobligations)

### Decided

specman's local requirements included hand-written restatements of rules from the imported
sources, so composition never had to derive them. On 2026-11-04 an agent with no context,
following only River's skill, recomposed the imported part of the package with five such items
hidden. It reproduced [tech.maxPageSize](../local/tech/etiquette.md#maxpagesize), [tech.idAbovePaging](../local/tech/etiquette.md#idabovepaging), and [tech.requestPacing](../local/tech/etiquette.md#requestpacing) in
substance, the paging details with help from [pageByIDAbove](#pagebyidabove). It reproduced
[tech.userAgent](../local/tech/etiquette.md#useragent) except for the version. It reproduced part of
[product.documentCommunityObligations](../local/product/community.md#documentcommunityobligations), missing that users should review what was created.

So the three fully reproduced items are withdrawn, and the composed items replace them.
[tech.userAgent](../local/tech/etiquette.md#useragent) is narrowed to the version, its local addition. [product.documentCommunityObligations](../local/product/community.md#documentcommunityobligations)
stays, and is composed into the composed requirement on documenting the user's obligations. The
single choke point that enforces pacing, and why it replaced an argument from slowness, are
design and move to `docs/arch.md`.

The same recomposition wrote out six imported obligations as birdsync rules, where the
migration had included them unchanged: the JWT header, posting only as the account holder,
authenticating only when necessary, posting only the user's own records, using only the media
the export lists, and attributing Macaulay assets. Their criteria are new, and uncovered until
guardrails exist.

---

## dailyRequestBudget

**birdsync enforces a 9,000-request daily budget in the client and across runs via downloaded created_at timestamps**

Date: 2026-11-08

Decided by: Sajmani

Status: accepted; amended by localStateCache

Affects: [inatapi.requestRate](../imported/inaturalist.org/inatapi/inatapi.md#requestrate), [inatterms.rateAndVolume](../imported/inaturalist.org/inatterms/inatterms.md#rateandvolume), [inatterms.dontBehaveLikeMachine](../imported/inaturalist.org/inatterms/inatterms.md#dontbehavelikemachine), [tech.dailyRequestBudget](../local/tech/etiquette.md#dailyrequestbudget)

### Decided

birdsync meets the daily half of [inatapi.requestRate](../imported/inaturalist.org/inatapi/inatapi.md#requestrate)
("around 10k API requests a day") without external state by enforcing a conservative 9,000-request
budget in two places ([tech.dailyRequestBudget](../local/tech/etiquette.md#dailyrequestbudget)):
`inat.Client` refuses requests past 9,000 in a single run (covering downloads and `--dryrun`), and
`birdsync()` requests `created_at` in the existing-observation download so it can estimate write
requests already made on the account in the past 24 hours (one create per recent observation, one
upload per attached or permanently failed asset, and one description update when assets were
handled), add the download and write requests of the current run, and stop cleanly before starting
an observation that would push the 24-hour total past 9,000. Because re-running birdsync is
idempotent ([product.idempotentRerun](../local/product/identity.md#idempotentrerun)), the user can
resume 24 hours later with the same command.

Two small residuals are accepted as negligible: concurrent birdsync processes started before
either finishes writing, and runs narrowed with `--after` or `--before` that omit observations
observed outside that date window even if synced earlier the same day.
---

## fuzzySpeciesBinomial

**Under --fuzzy, unkeyed observations also match by binomial species stem (Genus species)**

Date: 2026-11-10

Decided by: Sajmani

Status: accepted

Reaffirms: fuzzyDocsCorrected

Affects: [product.fuzzyMatching](../local/product/filtering.md#fuzzymatching), [product.fuzzyOffByDefault](../local/product/filtering.md#fuzzyoffbydefault), [product.incompleteKeyNotRecognized](../local/product/identity.md#incompletekeynotrecognized)

### Decided

Keep exact matching on common name and full scientific name, and additionally index and check the
binomial species stem (`Genus species`) whenever a scientific name begins with a capitalized genus
and a plain lowercase specific epithet (excluding single-token higher taxa, `sp.` entries, species
slashes, and hybrids containing `x` or `×`). Confirm that [fuzzyDocsCorrected](#fuzzydocscorrected)
still holds: `--fuzzy` applies to every observation lacking a complete birdsync sync key.

### Why

In issue #7, a manually entered iNaturalist observation refined by identifiers from species
(`Garrulus glandarius`, "Eurasian Jay") to subspecies (`Garrulus glandarius leucotis`,
"White-faced Jay") failed to fuzzy-match both the species record in eBird and the updated eBird
subspecific group record (`Garrulus glandarius leucotis/oatesi`, "Eurasian Jay (White-faced)").
Matching on the binomial stem resolves subspecies and subspecific-group refinements without extra
API requests or a cross-service taxonomy table ([product.noTaxonomyReconciliation](../local/product/scope.md#notaxonomyreconciliation)),
with the same documented trade-off as seeing the same species twice in one day.

---

## localStateCache

**birdsync caches per-account sync state locally by default to enable incremental updated_since downloads and exact 24-hour request budgeting**

Date: 2026-11-21

Decided by: Sajmani

Status: accepted

Amends: dailyRequestBudget

Affects: [product.downloadExistingObservations](../local/product/download.md#downloadexistingobservations), [product.incrementalStateCache](../local/product/download.md#incrementalstatecache), [tech.dailyRequestBudget](../local/tech/etiquette.md#dailyrequestbudget), [product.dryRunNoWrites](../local/product/dryrun.md#dryrunnowrites)

### Decided

birdsync maintains a local JSON state cache enabled by default at
`$XDG_STATE_HOME/birdsync/state.json` (falling back to `os.UserCacheDir()/birdsync/state.json`,
overridable via `--state`, and disabled when `--state=""`). The file is keyed by iNaturalist user
ID and stores cached observation summaries (both birdsync-keyed and unkeyed for `--fuzzy`), a
full-history `last_synced_at` watermark, and exact UTC timestamps of iNaturalist API requests from
the last 24 hours.

- On an unwindowed run (neither `--after` nor `--before`) with a valid watermark and without
  `--full`, birdsync downloads only observations modified since `last_synced_at` (with a 1-minute
  overlap buffer) via `updated_since`, merges them into the cached observations, and advances the
  watermark.
- `--full` ignores the watermark, downloads the full account history, and replaces the cached
  observations so manually deleted iNaturalist observations are reconciled.
- Date-windowed runs (`--after` or `--before`) perform a windowed download as before and never
  advance `last_synced_at`.
- The 24-hour API budget takes the maximum of the cached 24-hour request timestamps and the
  stateless `created_at` estimate, so updates to older observations and earlier download pages are
  counted accurately.
- `--dryrun` may read the cache but never creates or modifies the state file on disk.
- No credentials or tokens are ever written to the state file.

### Why

Full-history downloads on every run cost ~1 request/second per 200 observations and cannot see
updates made to older observations when estimating the 24-hour request budget. Using
`XDG_STATE_HOME` with an `os.UserCacheDir()` fallback keeps the implementation stdlib-only and
platform-independent ([tech.oneExternalDependency](../local/tech/deps.md#oneexternaldependency),
[tech.platformIndependent](../local/tech/deps.md#platformindependent)). The known limitation — iNaturalist's `updated_since` does not report deleted observations — is handled by `--full`.

---

## oauthPKCEAndCredentialStorage

**birdsync authenticates users with OAuth 2.0 PKCE, stores OAuth credentials in a dedicated 0600 file, and supports --login/--logout with INAT_API_TOKEN fallback**

Date: 2026-12-07

Decided by: Sajmani

Status: accepted

Affects: [inatapi.noGroupAccounts](../imported/inaturalist.org/inatapi/inatapi.md#nogroupaccounts), [product.credentialsFromEnvironment](../local/product/auth.md#credentialsfromenvironment), [product.promptForMissingCredentials](../local/product/auth.md#promptformissingcredentials), [product.onePositionalArgument](../local/product/cli.md#onepositionalargument), [tech.credentialsNeverExposed](../local/tech/safety.md#credentialsneverexposed)

### Decided

- **Public PKCE flow and embedded client ID:** birdsync embeds its registered public (`Confidential: false`) iNaturalist application `client_id` (`3MFAfsENvR8WoYeCMLgrKU0Kze8Rt_gqiT_lQcIKRYc`) with loopback redirect URI `http://127.0.0.1:8765/callback` (allowing `INAT_OAUTH_CLIENT_ID` override for tests and omitting any client secret). Login performs Authorization Code + PKCE `S256` against `/oauth/authorize` and `/oauth/token`, then calls `GET /users/api_token` with `Authorization: Bearer <oauth_access_token>` to mint a 24-hour JWT, caching the JWT until 5 minutes before its `exp` claim.
- **Dedicated `0600` credential store:** `tech.credentialsNeverExposed` is amended to permit persisting saved OAuth credentials (`oauth_access_token`, optional `oauth_refresh_token`, cached `api_token`, and `api_token_expires_at`) solely in a dedicated `0600` file at `$XDG_CONFIG_HOME/birdsync/credentials.json` (falling back to `os.UserConfigDir()/birdsync/credentials.json`), while continuing to forbid writing any credentials to `state.json`, logs, or errors. Standard-library storage avoids external keychain dependencies and platform-specific code ([tech.oneExternalDependency](../local/tech/deps.md#oneexternaldependency), [tech.platformIndependent](../local/tech/deps.md#platformindependent)).
- **CLI flags and resolution order:** Add `--login` (allowing zero positional arguments to log in and exit, or one export path to re-authenticate before syncing) and `--logout` (zero positional arguments, deleting saved credentials). Unauthenticated runs with `INAT_API_TOKEN` unset automatically start the browser PKCE flow (with manual callback URL/code paste fallback when browser opening or loopback binding fails). `INAT_API_TOKEN` (+ optional `INAT_USER_ID` / JWT claim / prompt) remains supported as highest-precedence manual/CI fallback, and `tools/dump` shares the same credential resolver. Resolves the open OAuth question previously in `proposals.md`.

### Why

Manual 24-hour JWT copy-pasting from `https://www.inaturalist.org/users/api_token` was the highest-friction step for users while stopping short of an explicit OAuth flow (`inatapi.noGroupAccounts`). Registering an approved non-confidential iNaturalist application lets `birdsync` obtain long-lived OAuth sessions via PKCE without embedding secrets, storing them separately from `state.json` with strict `0600` permissions while keeping the single-external-dependency Go build intact.

---

## directorySelectsLatestExport

**Passing a directory selects the newest eBird export inside it by modification time and reads .zip archives in memory**

Date: 2026-12-21

Decided by: Sajmani

Status: accepted

Affects: [product.csvExportInput](../local/product/scope.md#csvexportinput), [product.onePositionalArgument](../local/product/cli.md#onepositionalargument), [product.unopenableCsvExitsEarly](../local/product/cli.md#unopenablecsvexitsearly), [product.unusableInputExplained](../local/product/failures.md#unusableinputexplained)

### Decided

- **Explicit path stays required:** birdsync still requires the eBird export path argument (no zero-argument default to `~/Downloads`).
- **Folder auto-selection:** When given a directory (such as `~/Downloads` or an extracted eBird export folder), `ebird.ResolveInput` scans top-level entries for `ebird_*.zip`, `MyEBirdData*.csv` (handling browser duplicate names such as `MyEBirdData 6.csv`), and immediate subdirectories containing `MyEBirdData.csv`, picking the most recently modified candidate (breaking equal-timestamp ties deterministically by path), logging which export was chosen, and reading `.zip` files in memory without extracting to disk.
- **Fail before auth if empty:** If the folder contains no matching export, birdsync fails before contacting iNaturalist or starting OAuth login, naming the folder and listing the expected file patterns.

### Why

Users commonly pass `~/Downloads` directly instead of hunting for the latest timestamped `ebird_*.zip` or numbered `MyEBirdData *.csv`. Checking and resolving directories before authentication prevents wasting API requests or triggering browser login before rejecting an unusable folder.
