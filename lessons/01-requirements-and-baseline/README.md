# 01 · Requirements and baseline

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

_To do._

## Measurements

_To do._

## How it fails

_To do._

## My decision

_To do. I write it._
