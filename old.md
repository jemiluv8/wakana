# Wakana’s current heartbeat-to-duration architecture

Wakana’s current implementation is based on [Alan Hamlett’s public WakaTime duration example](https://gist.github.com/alanhamlett/0d0c496fe40d977dbdbf0abf0b34ec57). Both use boundary heartbeats, assign short gaps to the earlier event, and merge the resulting intervals. The [side-by-side examples](docs/wakatime-duration-design.md#what-changes-for-the-same-heartbeats) show which parts of Wakana’s adaptation the proposal would change.

## How activity flows today

```mermaid
flowchart LR
    A[Plugin heartbeats] --> B[Normalize and store heartbeat rows]
    B --> C[Read a window and look for boundary heartbeats]
    C --> D[Convert adjacent heartbeats to timed intervals]
    D --> E[Merge intervals into entity blocks]
    E --> F[Filter and adjust durations]
    F --> G[Duration API]
    F --> H[Summaries by dimension]
    H --> I[Stored summary fragments]
    F --> J[Day-by-day report and leaderboard totals]
```

1. **Ingestion.** The heartbeat API authenticates and resolves the user, fills placeholders, adds machine and editor metadata, validates timestamps, and inserts deduplicated rows. The repository serves time-window queries ordered by timestamp. The heartbeat service augments language metadata on reads. [Handler](internal/api/heartbeat.go) · [Repository](repositories/heartbeat.go) · [Heartbeat service](services/heartbeat.go)
2. **Duration reads.** `GET /api/v1/users/{user}/durations` parses the day and `slice_by` and calls `DurationService.Get`. That service loads the requested range and two boundary candidates. The current service passes entity grouping to the engine for every request, including requests for project grouping. [Route](internal/api/routes.go#L139) · [Handler](internal/api/durations.go) · [Service](services/duration.go#L41)
3. **Conversion.** Boundary handling may synthesize a heartbeat at a window edge when the adjacent events are close enough and share the slice value. The engine then sorts the events. Each event takes the time to its successor only when the gap is positive and strictly below the user’s timeout. The final event begins with zero duration. The merge pass groups consecutive intervals with equal slice values, case-insensitively, and can bridge a remaining gap equal to the timeout. Entity grouping also requires equal resolved activity categories. When blocks merge, their other metadata comes from the latest item. [Conversion and merge](services/durations_v2.go)
4. **Adjustments and output.** The service hashes and filters merged blocks. A zero-length block gets a 500 ms duration. When there is exactly one in-window heartbeat and one resulting block, the service assigns that block the full user timeout. These adjustments change the internal duration used by totals while leaving the serialized duration in seconds at its earlier value. The output timestamp is serialized to whole Unix seconds. [Adjustments](services/duration.go#L82) · [Serialization and totals](models/duration.go)
5. **Summaries.** The summary service reads stored summary fragments, computes missing ranges, merges results, and applies aliases and project labels. Fresh summaries sum durations per dimension and truncate each aggregated bucket to whole seconds. Background aggregation writes summary fragments from the same duration service. Weekly reports and leaderboard totals also use a separate day-by-day pass over durations. [Summary service](services/summary.go) · [Background aggregation](services/aggregation.go) · [Day-by-day totals](services/duration.go#L154)

The effective timeout comes from the user’s stored seconds setting. The model declares a 231-second database default and uses 15 minutes as the application fallback when the stored setting is unset. [User settings](models/user.go)

The public example merges by project and its mini-duration pass leaves the final event at zero. Wakana’s service groups by entity and category, then applies its own zero-duration and singleton adjustments. The example accepts boundary events supplied by its caller. Wakana has to select those events from storage and applies an additional grouping check at the boundary. [Public example](https://gist.github.com/alanhamlett/0d0c496fe40d977dbdbf0abf0b34ec57) · [Wakana conversion](services/durations_v2.go) · [Wakana service](services/duration.go)

## Findings to preserve as baseline cases

| Finding | Effect |
| --- | --- |
| The duration API validates `slice_by`, then the service hardcodes entity grouping. | Project, language, or machine requests can return the same entity blocks. [Duration service](services/duration.go#L41) |
| The forward lookup receives `from` and searches from one second later. | It can select another heartbeat inside the requested period and miss the actual successor after its end. Boundary handling also compares slice values before sorting the input. [Boundary lookups](services/duration.go#L54) · [Boundary conversion](services/durations_v2.go#L224) |
| The duration endpoint parses the date in UTC, then converts that instant to the user’s timezone before deriving the day. | A requested date can resolve to the previous local day in a zone west of UTC. [Date handling](internal/api/durations.go#L25) |
| Short intervals can merge even when language, branch, editor, or machine changes within the same entity and category. | Earlier activity can be attributed to the last item’s metadata. Filtering after the merge inherits that attribution. [Merge](services/durations_v2.go#L165) · [Filtering](services/duration.go#L137) |
| Zero-duration fallback and the single-heartbeat timeout update the internal value only. | Summed JSON rows and `grand_total` can disagree. Also, the exact-timeout gap can contribute through the merge even though the first pass rejected that gap. [Adjustments](services/duration.go#L82) · [Merge](services/durations_v2.go#L136) |
| Missing metadata is represented inconsistently. | The engine emits `Unknown`. Unknown project filtering checks for an empty project, and report totals compare language against lowercase `unknown`. Both checks can miss the engine’s placeholder. [Duration labels](services/durations_v2.go#L32) · [Filtering and reports](services/duration.go#L137) · [Summary constants](models/summary.go#L26) |
| A fresh summary reports its end as the start of its last duration. | Its reported bounds can omit the last block’s length. Stored-fragment coverage is worth testing separately from the first and last activity timestamps. [Summary bounds](services/summary.go#L219) |

The existing [duration tests](services/durations_test.go) exercise a cross-day case, entity and category handling, and a larger heartbeat snapshot. The [heartbeat capture fixture](testing/e2e/testdata/heartbeats.ndjson) exercises ingestion and readback. It provides realistic input for comparing duration engines once we add expected duration and summary outputs.
