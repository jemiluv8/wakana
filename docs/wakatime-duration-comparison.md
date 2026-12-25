# Wakana duration calculation comparison

The PGlite replay stored 10,867 unique heartbeats from 23,604 submissions. Both calculations use UTC and the replay account’s 231-second timeout. December activity is frozen through `2026-12-25T19:46:18.535Z`. [Legacy total snapshot](../testing/e2e/testdata/activity-totals.snapshot.json) · [Legacy duration rows](../testing/e2e/testdata/activity-durations.snapshot.json) · [Precise calculation snapshot](../testing/e2e/testdata/activity-precise.snapshot.json)

| UTC period | Legacy row sum | Attributed row sum | Row sum change | Legacy range summary | Attributed range summary | Summary change |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Dec 23 | 7,198.980 s | 7,198.980 s | 0.000 s | 7,234 s | 7,198 s | −36 s |
| Dec 21–27 | 15,237.564 s | 15,237.564 s | 0.000 s | 15,289 s | 15,236 s | −53 s |
| Dec 1–31 | 80,912.347 s | 80,953.850 s | +41.503 s | 81,174 s | 80,949 s | −225 s |

The row sums add the durations returned for each day. The summary columns each use one request for the entire period and retain whole-second project buckets. The old summary includes legacy adjustments for zero-length blocks and singleton days. The new summary counts qualifying heartbeat gaps and assigns their time before merging, then truncates each project bucket to whole seconds. This explains how a summary can decrease while the sum of duration rows stays steady or increases.

Duration rows now serialize fractional Unix timestamps. Both engines kept subsecond elapsed time internally, while the old response truncated row start times.

On Dec 23, the old entity timeline has 376 rows and the new project timeline has 5. Those counts reflect different grouping. The Dec 23 TypeScript summary moves from 2,785 to 2,760 seconds and Go moves from 490 to 487 seconds.

The full API E2E suite passed for this comparison. Badge and summary unit-test failures also reproduced on the pre-change commit. Hosted WakaTime responses still need to be compared against the same heartbeat stream.
