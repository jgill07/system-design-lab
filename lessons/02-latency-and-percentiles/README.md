# 02 · Latency and percentiles

Status: in progress (session 1 of 4: percentiles done, throughput and
saturation open).

## Concept

### Percentile

```
10 requests, sorted from fast to slow

position:   1    2    3    4    5    6    7    8    9    10
          [ . ][ . ][ . ][ . ][ . ][ . ][ . ][ . ][ . ][ . ]
                               ▲                   ▲
                              p50                 p90
                      half of the requests   9 of 10 requests
                      are this fast          are this fast
                      or faster              or faster
```

Picture: a pizza shop writes down the minutes of every delivery and sorts
the list. p50 is the delivery in the middle. p90 is the delivery that only
1 of 10 customers waited longer than.

```
position = percentile ÷ 100 × number of requests   (round up)
pN       = the latency at that position in the sorted list
```

Nines and percentiles read the same list in opposite directions:

| | Nines | Percentile |
|---|---|---|
| You fix | a limit (200 ms) | a share of requests (99%) |
| You get | a share: 99.9% were good | a value: p99 = 180 ms |
| Unit | % | ms |

### The average hides the tail

Ten redirect latencies, invented for the exercise (not a measurement):

```
 11  12  12  13  13  14  14  15  16 ................ 900   (ms)
                  ▲               ▲        ▲           ▲
                 p50             p90    average       p99
                13 ms           16 ms   102 ms       900 ms
```

| Number | Calculated by me | True for |
|---|---|---|
| Average | 1,020 ms ÷ 10 = 102 ms | no user: 9 are far under it, 1 is far over it |
| p50 | position 50 ÷ 100 × 10 = 5 → 13 ms | the typical user |
| p90 | position 90 ÷ 100 × 10 = 9 → 16 ms | almost all users |
| p99 | position 99 ÷ 100 × 10 = 9.9 → 10 → 900 ms | the slowest user |

Pattern: one slow request moves the average, but it does not move the
percentiles below it. The tail (the slow end of the list) appears only in
the high percentiles.

### The tail at scale

```
slow requests = total requests × share above the percentile

1,000,000 redirects per day, p99 = 900 ms   (invented for the exercise)
100 − 99 = 1%   →   1 ÷ 100 = 0.01   →   1,000,000 × 0.01 = 10,000
```

10,000 redirects per day are slower than 900 ms. Calculated by me.

Pattern: a small percent of a large number is a large number.

### Percent and percentile are different things

| | Percent | Percentile |
|---|---|---|
| What it is | a share: X of every 100 | a value from a sorted list, read at a position |
| What you do | count | sort, find the position, read |
| The answer | a % | the unit of the list (ms) |
| Example | "99.5% of the create requests succeeded" | "p99 of the create requests was 280 ms" |

Availability is a percent: each request is only good or bad, so there is
nothing to sort. Latency uses percentiles. The 99 in p99 is a percent of
the list; it is position 99 only when the list has 100 requests.

Every percentile is two sentences. For p95 = 120 ms: "95 of every 100
redirects take 120 ms or less" and "5 of every 100 are slower than 120 ms".

## What changed

Not written yet (session 2).

## Measurements

Not written yet (session 2).

## How it fails

Not written yet (session 3).

## My decision

Not written yet (session 4). Written by me.
