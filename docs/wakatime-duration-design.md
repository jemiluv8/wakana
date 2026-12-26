# A WakaTime-compatible duration engine for Wakana

Wakana already implements the core of [Alan Hamlett’s public WakaTime duration example](https://gist.github.com/alanhamlett/0d0c496fe40d977dbdbf0abf0b34ec57). Keep the adjacent-heartbeat calculation and review the adaptations Wakana added around it. Derive duration timelines and summary totals from the same attributed intervals, then check the edge cases against WakaTime’s API before changing existing totals. See [Wakana’s legacy architecture](../old.md) for the baseline.

## What changes for the same heartbeats

Both designs start by assigning a short gap to the earlier heartbeat. Legacy Wakana used merged entity blocks as input to filtering and summaries. The current calculation preserves each gap’s original metadata for accounting and merges intervals when building the requested timeline.

Assume a five-minute timeout and no nearby events outside the examples.

| Input | Legacy Wakana | Current Wakana |
| --- | --- | --- |
| One heartbeat at `10:00`. | The duration row shows 0 seconds, but the grand total counts 300 seconds. | The day counts 0 seconds and returns an empty timeline. |
| Three heartbeats for the same file and category. The language is Go at `10:00`, then Python at `10:02` and `10:04`. | The merge produces one four-minute block labeled Python. The language summary gives all four minutes to Python. | The summary gives two minutes to Go and two to Python. A project timeline can still show four continuous minutes for that project. |
| Several files in one project, with short gaps, and a request for `slice_by=project`. | The service still groups by entity, so the response can split when the file changes. | The project timeline can join touching intervals across files. Requesting `slice_by=entity` preserves those file boundaries. The counted time stays the same. |

The hosted WakaTime API still needs to be measured for singleton and grouping details. Its [public example](https://gist.github.com/alanhamlett/0d0c496fe40d977dbdbf0abf0b34ec57) documents the timeout calculation.

## Compare the implementation

Wakana derives duration rows from stored heartbeats at request time. The existing duration snapshots capture API rows, and the database persists summary fragments. The duration calculation reads an expanded heartbeat window in one query and calculates fresh intervals for the requested range.

- `GET /api/compat/wakatime/v1/users/current/durations?date=2026-12-23&timezone=UTC` uses the new calculation and returns fractional epoch starts and durations in seconds. It accepts `project`, comma-separated `branches`, an integer `timeout` in minutes, `writes_only`, and the supported `slice_by` values.
- `GET /api/v1/users/current/durations?date=2026-12-23` exposes the same calculation through Wakana’s native duration response with a grand total. Its default entity slice provides the metadata used by the day dashboard.
- `GET /api/v1/summary?from=2026-12-23T00:00:00Z&to=2026-12-24T00:00:00Z` summarizes the same attributed intervals over a half-open range. Summary buckets retain Wakana’s whole-second serialization. A one-time database cutoff keeps fragments from the old calculation out of active totals. Older ranges are recomputed from retained heartbeats.

The calculation filters writes before pairing and applies project and branch filters after attributing each gap. These are candidate behaviors pending a comparison with hosted WakaTime responses for the same heartbeat stream. Dependency slicing and WakaTime’s AI metrics require additional heartbeat data. [WakaTime Durations](https://wakatime.com/developers#durations)

```sh
WAKANA_E2E_ACTIVITY_BASELINE="$PWD/tmp/activity-baseline-v1" \
go test -tags=e2e -count=1 -v ./testing/e2e -run '^TestActivityBaseline$'
```

See the [frozen capture comparison](wakatime-duration-comparison.md) for the measured day, week, and month results.

## Evidence from WakaTime

- **API contract.** The Heartbeats API exposes events for a day, including fractional epoch timestamps and activity metadata. The Durations API exposes start times and lengths in seconds for a requested local day. It supports project and branch restrictions, timeout, writes-only, timezone, and grouping. Project is the default grouping. The Summaries API exposes day-by-day totals with related controls. [Heartbeats](https://wakatime.com/developers#heartbeats) · [Durations](https://wakatime.com/developers#durations) · [Summaries](https://wakatime.com/developers#summaries)
- **Timeout behavior.** The default is 15 minutes. In the FAQ’s worked example, a 13-minute pause contributes with a 15-minute timeout and contributes zero with a 10-minute timeout. Extending the timeout adds no time at the edges of the observed activity. [Keystroke timeout FAQ](https://wakatime.com/faq#keystroke-timeout)
- **Public reference.** The example linked from the FAQ assigns a short gap to the earlier heartbeat, leaves the final heartbeat with zero base duration, and uses neighboring days’ events to extend short intervals to the day boundary. Its merge pass compares project names case-insensitively and may rejoin blocks when the remaining gap equals the timeout. It also has a separate path for external durations. Treat this as evidence for a default-project model. The hosted API’s behavior for every `slice_by` value, filter order, boundary case, and rounding rule still needs measurement. [Public example linked by WakaTime](https://gist.github.com/alanhamlett/0d0c496fe40d977dbdbf0abf0b34ec57)

## Proposed architecture

### 1. Resolve the request once

Resolve the user, local date or date range, IANA timezone, effective timeout, writes-only setting, and projection. Parse a date directly in the chosen timezone and use a half-open range `[local midnight, next local midnight)`. Compute the next midnight as a calendar date so 23- and 25-hour days work. Send the same timeout and timezone to both services when comparing results.

### 2. Read an ordered heartbeat window

Fetch normalized heartbeats in `[start, end)`, the closest predecessor strictly before `start`, and the closest successor at or after `end`. Use one consistent snapshot for all three reads. Order by event time and a stable secondary key, such as the stored heartbeat ID. Collapse exact duplicates. Keep conflicting events with the same time in a deterministic order until evidence warrants a different policy. If write filtering determines which events can establish adjacency, apply it to the boundary queries as well.

### 3. Convert to attributed intervals

Start with the public example’s adjacent-pair rule. Each pair whose positive gap is strictly less than the timeout yields an interval attributed to the earlier heartbeat. Intersect each interval with the requested window. A gap beyond the timeout and a lone event with no qualifying neighbor contribute zero. Carry original dimensions such as project, branch, language, editor, machine, and resolved category on every interval so aggregation preserves attribution. Keep timestamps and elapsed time in native precision, with one rounding rule at serialization.

A literal reference comparison needs a separate test for equality at the timeout. The sample has a strict gap check followed by an inclusive project merge. The proposed initial accounting rule keeps that exact-threshold gap empty. If hosted behavior confirms the bridge, implement it as an explicit compatibility policy and test its impact on totals and alternative slice keys. Also compare the public example’s boundary synthesis with clipping an actual interval when the boundary events change project or the requested day contains no heartbeat.

### 4. Project or aggregate the same intervals

The timeline coalesces touching intervals with the chosen grouping key. Break a block when it would otherwise span an idle gap or misrepresent metadata exposed in that response. Summaries group the original intervals by each requested dimension. That keeps a language change visible even when the project timeline looks continuous. Use the same retained intervals for filtering and grand totals. An initial candidate applies project and branch filters after forming intervals. Probe whether WakaTime instead filters heartbeats before forming pairs. Test that choice separately from writes-only, which is also an open ordering question.

Canonical accounting should satisfy these invariants.

- Intervals stay inside the request window and have positive length.
- Within a single user’s timeline there are no overlapping contributions from different machines. Preserve machine ownership on each interval and use a fixture with interleaved machines to check whether WakaTime follows this policy.
- Each supported slice conserves the same total before display rounding. Each single-valued summary dimension adds up to the retained total when the unknown bucket is included.
- Recomputing a fixed heartbeat snapshot and policy returns the same answer, regardless of ingestion order for events with different timestamps.
- Summing neighboring local days gives the same duration as computing their combined range under the same policy, with the same boundary context.

Treat external or calendar durations as a separate input and defer precedence rules until we have overlap cases. Defer dependency grouping until the normalized heartbeat model supplies the data and we have evidence for how multi-valued dependencies affect totals. [External durations API](https://wakatime.com/developers#external-durations)

## Test against the public behavior

Use two sources of input. The [sanitized heartbeat capture](../testing/e2e/testdata/heartbeats.ndjson) provides realistic batches and metadata. Small synthetic timelines let us change one variable at a time. A local fixture gives us known inputs and reproducible Wakana output. Establish WakaTime output separately through authorized API reads or a dedicated test account. Store sanitized, fixed-date responses in test fixtures so normal CI can replay the comparisons locally.

For each WakaTime sample, keep the raw heartbeats for the requested day and both neighboring days, the durations for explicit request options, and the corresponding daily summary. If checking a filter, collect both filtered and unfiltered responses against the same underlying events. Keep account rules and external durations out of the initial comparison corpus. Allow for ingest delay and confirm that all intended heartbeats are visible before recording the result. Record event identity, request options, fixture timezone, and observed outputs while omitting credentials and identifying metadata. [Heartbeats API](https://wakatime.com/developers#heartbeats) · [Durations API](https://wakatime.com/developers#durations) · [Summaries API](https://wakatime.com/developers#summaries)

| Probe | Candidate result or question |
| --- | --- |
| One event at `10:00` with no neighbors | Zero counted time. Record whether the API emits a zero-length row. |
| Same project at `10:00` and `10:04`, timeout 5 min | 240 seconds from the first event. The last event adds zero. |
| Same project at `10:00` and `10:05`, timeout 5 min | Candidate counts zero. The public example’s merge can bridge the full gap. Check hosted behavior for the same and different project labels, then probe just below and above the boundary. |
| Same project at `10:00` and `10:13` | With a 10-minute timeout the candidate counts zero. With 15 minutes it counts 780 seconds. |
| A at `10:00`, B at `10:02`, A at `10:04`, timeout 5 min | Candidate assigns 120 seconds to each project. Filtering to A after attribution yields 120 seconds. Prefiltering the events would yield 240 seconds. |
| Same entity, language or machine changes between short gaps | Compare row boundaries and metadata under each grouping. Check whether summary dimensions retain both allocations. |
| Writes at `10:00` and `10:04`, non-write at `10:02`, timeout 5 min | Compare pairing write events first with pairing every event and filtering attributed intervals. They yield 240 and 120 seconds respectively under the candidate gap rule. |
| `23:59:30` and `00:00:30`, timeout 5 min | Candidate gives 30 seconds to each day. Repeat with a project change, explicit timezone, and daylight-saving transitions. |
| Same time, duplicate, out-of-order, late arrival | Check tie-breaking, duplicate handling, comparison stability, and which day summaries must refresh. |
| Many fractional intervals | Compare per-row serialization, daily totals, and per-dimension sums. Base tolerances on observed API precision and keep row-shape mismatches visible even when totals agree. |

## Remaining verification

1. Add observed WakaTime responses for matched fixtures. Compare timeout boundaries, attribution, filtering, and rounding by day and project.
2. Verify persisted summary reuse when account settings or metadata rules change. For late, edited, or deleted heartbeats, compare the old and new neighboring intervals to identify every date that needs recomputation.
