# Roadmap

36 lessons in 6 phases. A URL shortener that grows lesson by lesson.

```
Phase 0         Phase 1          Lesson 10        Phase 2        Phase 3       Phase 4         Phase 5
Define     →    Fundamentals →   Observability →  Think at  →    Patterns →    Complete   →    Operate in the
and measure                                       scale                        designs         real world
01–03           04–09            10               11–17          18–27         28–31           32–36
```

## Resume point

- **Lesson:** 02 · Latency and percentiles
- **Session:** 1 (Concept), second part
- **Next step:** percentiles are done and written in the README (how to
  calculate them, the average against p50/p90/p99, the tail at scale),
  and I explained them in my own words. Still open in session 1:
  throughput and saturation. Then session 2: the first k6 test

## How to read the tables

| Column | Meaning |
|---|---|
| Where | **S** = in the shortener · **L** = separate lab in `labs/` · **D** = design on paper, nothing built |
| Status | ⬜ pending · 🟡 in progress · ✅ finished (only when I confirm it) |

The title of each lesson becomes a link to its folder when the lesson
starts.

## Phase 0 · Define and measure

| # | Lesson | Concepts | Lab | Where | Status |
|---|---|---|---|---|---|
| 01 | [Requirements and baseline](lessons/01-requirements-and-baseline/README.md) | Functional and non-functional requirements, SLI/SLO/SLA | Write the requirements of the shortener; start the minimal version (API + Postgres) | S | ✅ |
| 02 | [Latency and percentiles](lessons/02-latency-and-percentiles/README.md) | Latency, throughput, p50/p95/p99, saturation | First test with k6: average against p99, and the point where it saturates | S | 🟡 |
| 03 | Back-of-the-envelope | QPS, storage, bandwidth, latency numbers | Estimate the size of 100M URLs; load 1M and measure | S | ⬜ |

## Phase 1 · Fundamentals

| # | Lesson | Concepts | Lab | Where | Status |
|---|---|---|---|---|---|
| 04 | Networking | DNS, TCP, TLS, cost of a round trip, connection pooling | Add latency between the API and the database; new connection against reused connection | S | ⬜ |
| 05 | Load balancing | Vertical and horizontal scaling, stateless services, L4/L7, health checks | Three copies of the API behind a load balancer; stop one | S | ⬜ |
| 06 | APIs at scale | Pagination, idempotency, rate limiting, timeouts and retries | Offset against cursor with 1M rows; cause a retry storm | S | ⬜ |
| 07 | Data modeling and storage | Access patterns, SQL against NoSQL, B-tree against LSM-tree, ID generation | Compare strategies for the short code: counter, hash, random | S | ⬜ |
| 08 | Indexes | B-tree, composite and covering indexes, execution plan | Same query with and without an index; how much it slows the writes | S | ⬜ |
| 09 | Transactions | ACID, isolation levels, anomalies | Two users ask for the same alias at the same time; a click counter that loses data | S | ⬜ |

## Lesson 10 · See inside the system

It goes here, before we scale, so that all the next labs show in a metrics
panel and not only in the k6 result.

| # | Lesson | Concepts | Lab | Where | Status |
|---|---|---|---|---|---|
| 10 | Observability | Metrics, logs, traces, alerts on the SLO | Set up the metrics panel; find a slow dependency with a trace | S | ⬜ |

## Phase 2 · Think at scale

| # | Lesson | Concepts | Lab | Where | Status |
|---|---|---|---|---|---|
| 11 | Caching | Cache-aside, write-through, TTL, invalidation, cache stampede, Bloom filter | Redis in front of the redirects; measure hit rate; cause a cache stampede | S | ⬜ |
| 12 | CDN and HTTP caching | Cache headers, edge cache, 301 against 302 | An HTTP cache in front of the system; what analytics lose with a 301 | S | ⬜ |
| 13 | Replication | Leader and followers, synchronous against asynchronous, lag, failover | Postgres replica; create a link and not find it on read | S | ⬜ |
| 14 | Coordination | Leader election, consensus (the idea of Raft), split brain, clocks | etcd cluster of three nodes; stop the leader and split the network | L | ⬜ |
| 15 | Sharding | Range and hash partitioning, shard key, hot keys | Split the shortener into three databases; one hot key | S | ⬜ |
| 16 | Consistent hashing | Hash ring, virtual nodes | Add a shard: data that moves with modulo against consistent hashing | S | ⬜ |
| 17 | CAP and consistency | CAP, PACELC, strong and eventual consistency, read-your-writes | Split the network between nodes and choose: reject writes or accept divergence | S | ⬜ |

## Phase 3 · Patterns

The order inside this phase is flexible.

| # | Lesson | Concepts | Lab | Where | Status |
|---|---|---|---|---|---|
| 18 | Scaling reads | Combine cache, replicas and CDN; find the bottleneck | Reads × 10: what breaks first and why | S | ⬜ |
| 19 | Scaling writes | Queues, streams, backpressure, batches | Record each click: direct write against Kafka with a batch consumer | S | ⬜ |
| 20 | Service boundaries | Monolith against microservices, synchronous against asynchronous, events | Separate analytics as a service; stop it and see if the redirects continue | S | ⬜ |
| 21 | Real-time updates | Polling, SSE, WebSockets, pub/sub | Live click counter: polling against SSE | S | ⬜ |
| 22 | Long-running tasks | Workers, retries, dead-letter queue | Verify the destination URL in the background; a worker that dies in the middle | S | ⬜ |
| 23 | Multi-step processes | Sagas, outbox, at-least-once and idempotency | Purchase of a plan: charge, activate, notify; failure between steps | L | ⬜ |
| 24 | Contention | Optimistic and pessimistic locks, distributed locks | Two buyers for the same seat | L | ⬜ |
| 25 | Large blobs | Object storage, presigned URLs, multipart upload | Upload a large file through the API against directly to storage | L | ⬜ |
| 26 | Text search | Inverted index, search engine | Search links: LIKE, Postgres full-text and OpenSearch | L | ⬜ |
| 27 | Proximity | Geohash, spatial indexes | Places near a point with one million locations | L | ⬜ |

## Phase 4 · Complete designs

We do not build here. I design from start to end (requirements, estimate,
design, bottlenecks, trade-offs), Claude is the interviewer, and we measure
only the most uncertain point of the design.

| # | Lesson | What it trains | Where | Status |
|---|---|---|---|---|
| 28 | The shortener at 100× | Complete review of my own system | D | ⬜ |
| 29 | News feed | Fan-out on write against fan-out on read | D | ⬜ |
| 30 | Chat | Message order and delivery guarantees | D | ⬜ |
| 31 | Metrics monitoring | Very high write volume and time series | D | ⬜ |

## Phase 5 · Operate in the real world

| # | Lesson | Concepts | Lab | Where | Status |
|---|---|---|---|---|---|
| 32 | Reliability | Redundancy, circuit breakers, graceful degradation | Redis fails: the system still answers, but slower | S | ⬜ |
| 33 | Changing a running system | Migrations without downtime, canary, blue-green, feature flags | Change a column under load without one error | S | ⬜ |
| 34 | Disaster recovery | Backups, RPO and RTO, multiple regions | Delete the database, restore it and measure how much was lost | S | ⬜ |
| 35 | Security | Authentication, authorization, encryption, abuse, threat model | Enumerate sequential codes; the shortener used for phishing | S | ⬜ |
| 36 | Cost | Cost per request, where the money goes | Put a price on the final architecture with public prices, at three traffic sizes | S | ⬜ |

## Out of the roadmap, on purpose

| Topic | Why it is out |
|---|---|
| Services of one specific cloud provider, Kubernetes | The roadmap teaches concepts that apply to any provider |
| Analytics and data pipelines (OLTP against OLAP, data warehouses) | It is almost a separate specialty |
| AI systems (model serving, RAG) | Another branch; candidate for a second roadmap |

## Backlog

Good ideas that would make a lesson grow. We write them here and decide
later.

- (empty)

## Progress log

| Date | Lesson | Note |
|---|---|---|
| 2026-12-10 | 01 | Session 1: functional requirements and the SLOs for create and redirect are written |
| 2026-12-10 | 01 | Session 2: the baseline runs (Go API + Postgres). Redirect 0.9 ms and create about 2 ms inside the server |
| 2026-12-10 | 01 | Session 3: stopped Postgres and the API. A restart costs 0.2 s; the real danger is a failure nobody notices |
| 2026-12-10 | 01 | Session 4: a crash with no restart policy stays down; with the policy it is back in 0.3 s. "My decision" is written |
| 2026-12-10 | 01 | Lesson finished and confirmed by me. `explore.html` added with the whole lesson |
