# 01 · Requirements and baseline

Interactive page: open [`explore.html`](explore.html) in the browser. It has
the whole lesson on one page, and three panels to move: availability in
time, the two judgments of a request, and the error budget. It simulates;
the real numbers are the ones below.

## Concept

### Functional and non-functional requirements

```
                      REQUIREMENTS
                           │
          ┌────────────────┴────────────────┐
          ▼                                 ▼
     FUNCTIONAL                      NON-FUNCTIONAL
  what the system does           how well it does it

  "A user can ..."               "The system must be ..."
  a feature, an action           fast, available, durable, ...
  a test says yes or no          you measure it with a number
```

Picture: a restaurant. The **menu** is the functional part: what you can
order. The **service** is the non-functional part: the food arrives in 15
minutes, and the restaurant is open every day.

Why it matters: functional requirements decide **what** we build.
Non-functional requirements decide the **architecture**. Two systems with
the same features can need very different designs.

### SLI, SLO and SLA

```
   SLI                      SLO                        SLA
   Indicator                Objective                  Agreement
   what we MEASURE    →     the TARGET we want   →     the PROMISE to the customer
   a number                 a number + a limit         a contract + a consequence

   "minutes from order      "95% of pizzas arrive      "30 minutes,
    to door"                 in less than 30 min"       or the pizza is free"
```

Picture: a pizza delivery. The SLI is the clock. The SLO is the goal of the
team. The SLA is the promise printed on the box.

The SLO is stricter than the SLA: the team wants to see a problem before it
breaks the promise. Source:
[Google SRE book, chapter 4](https://sre.google/sre-book/service-level-objectives/).

### Requirements of the shortener

Functional (written by me):

- A user can create a short version of a URL.
- A user can open the short link, and our system redirects them.

Out of scope:

- Updating the URL redirection.
- Deleting a short link. It is easier to exercise what we want.

Non-functional (targets chosen by me):

| Action | Quality | SLI: what we measure | SLO: my target |
|---|---|---|---|
| Create | Availability | good create requests ÷ all create requests | 99% (7.2 h down per month) |
| Create | Latency | time between our server receiving the request and sending the answer | 95% in less than 300 ms |
| Redirect | Availability | good redirects ÷ all redirects | 99% (7.2 h down per month) |
| Redirect | Latency | time between our server receiving the request and sending the 302 | 95% in less than 500 ms |
| Redirect | Durability | links still there ÷ links saved | No number yet; set in lesson 34 |

Why these numbers:

- Availability 99%: a good starting point. A broken redirect affects most
  of the users, so it has an availability SLO too.
- Redirect latency: the clock covers only our side. The destination page
  is another system, with its own time.

```
allowed downtime = total time × (1 − availability)

99%     →  43,200 min × 0.01   = 432 min = 7.2 h per month
99.9%   →  43,200 min × 0.001  = 43.2 min per month
99.99%  →  43,200 min × 0.0001 = 4.32 min per month
```

Latency reference points (100 ms feels instant, 1 s is noticed):
[Nielsen Norman Group](https://www.nngroup.com/articles/response-times-3-important-limits/).
What a redirect is:
[MDN, Redirections in HTTP](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Redirections).

## What changed

Before: nothing. After: the smallest system that meets the two functional
requirements.

```
            ┌──────────────────────────┐          ┌────────────────────┐
  client ─► │  Go API  (one container) │ ───────► │  Postgres 18       │
            │  POST /links     → 201   │   pgx    │  table: links      │
            │  GET  /{code}    → 302   │   pool   │  UNIQUE (code)     │
            │  GET  /healthz   → 200   │          │                    │
            └──────────────────────────┘          └────────────────────┘
```

Start it from this folder:

```
docker compose up -d --build --wait
curl -i -X POST localhost:8080/links -d '{"url": "https://go.dev"}'
curl -i localhost:8080/<code>
```

Everything runs on one machine. If the API or Postgres stops, the system
stops. Both containers have `restart: unless-stopped`, so Docker starts a
crashed process again (see "My decision").

## Measurements

| What | My estimate | Measured | My SLO |
|---|---|---|---|
| One redirect, inside the server (`duration_ms` in the log) | None: I measured before I estimated | 0.921 ms | 95% under 500 ms |
| The same redirect, seen by the client (`curl`, `time_total`) | — | 3.772 ms | — |
| One create, inside the server (`duration_ms` in the log) | 1 to 1.5 ms | 1.736 to 2.009 ms | 95% under 300 ms |

What the numbers showed:

- The client waits about 4 times longer than our server works. The
  difference is the TCP connection and Docker moving the data. Our SLI does
  not count it.
- A create (write) takes about 2 times longer than a redirect (read): a
  write must be saved to disk before Postgres answers.
- My create estimate was low, but in the right order of magnitude. I
  thought the first create (2.2 ms) was slow because it opened the database
  connection. It did not: the API opens the connection when it starts. The
  2 ms is the normal cost of a write here.

How it was run:

- One request at a time with `curl`, no load. Three rows in the table.
- macOS on Apple silicon (arm64). Docker Desktop 28.0.4 with 11 CPUs and
  11.7 GiB of memory. API and Postgres 18.7 in two containers on the same
  machine. A minikube container was also running.
- These numbers show the mechanism, not production: there is no real
  network, no load and almost no data. Lesson 02 measures under load.

## How it fails

The API depends on Postgres. We stopped each one on purpose.

```
Postgres stopped:   client ──► API ──✗──► Postgres      the client gets 500
API stopped:        client ──✗──► API                   the client gets nothing
```

| | Postgres stopped | API stopped |
|---|---|---|
| The client gets | `500`, `{"error":"internal error"}` | No answer: `curl` fails to connect |
| Our request log | `status: 500` and an `ERROR` line with the reason | Nothing |
| `/healthz` | `503` | No answer |
| How to detect it | Count the `5xx` in the log; call `/healthz` | Only from outside the API |
| Recovery | By itself: the pool opens a new connection | By itself after a restart |

What I measured (same machine and setup as in "Measurements"):

| What | My prediction or estimate | Measured |
|---|---|---|
| Redirect with Postgres stopped | `500` | `500` after 61 ms (a good redirect takes 0.9 ms) |
| Recovery when Postgres comes back, with no API restart | It works again by itself | `302`; the first redirect took 12 ms, because it opened a new connection |
| Redirect with the API stopped | No connection, and nothing in the log | No connection, and nothing in the log |
| Downtime of one API restart | 1 to 2 s | About 0.2 s (1 failed request of 60, one request every 0.1 s) |

| A crash of the API (`scripts/crash-api.sh`), with no restart policy | It will not come back | It did not come back: `Exited (137)`, down until a person acts |
| The same crash, with `restart: unless-stopped` | 0.5 s | About 0.2 to 0.3 s (2 failed requests of 60) |

What it means for my SLO of 99% (432 minutes of downtime per month):

```
432 min × 60 = 25,920 s of budget
25,920 s ÷ 0.2 s = 129,600 restarts per month (one every 20 seconds)
```

- Restarts are not the danger for my SLO: the container restarts very fast.
- The danger is a failure that nobody notices, for example the machine
  dies and we have only one.
- A system cannot report its own death. When the API is down it counts no
  requests, so an availability number counted by the API still says 100%.
  Something outside must watch it.

## My decision

The question: the API process crashes at 3 a.m. What brings it back?

| Option | Cost |
|---|---|
| a. Nothing: a person restarts it | Zero |
| b. Restart policy (`restart: unless-stopped`) | One line in `compose.yaml` |
| c. Outside monitor that alerts a person | Another system (lesson 10) |
| d. Second copy behind a load balancer | Large (lesson 05) |

Written by me:

- **Decision:** I choose the restart policy option, because it's only one
  line and adds a lot of benefits, like automating the restarts and making
  my system up and running again.
- **Why:** it's one line and it cuts the downtime from "until a person
  notices", which could be hours, to 0.3 seconds, which is a huge impact.
- **What I rejected:** the crash with no policy, because it means it's down
  until a person acts, and that is dangerous and could bring my SLO down.
  Another option would be a second copy behind a load balancer, but that's
  for a future lesson, so I'm skipping that here.
- **When I would change my mind:** when the restart policy is not enough,
  so I need an alarm or another system to report that my process keeps
  crashing instead of self-healing.
