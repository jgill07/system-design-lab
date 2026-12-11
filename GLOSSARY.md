# Glossary

Terms and definitions in simple English. Each term goes here at the moment
it appears in a lesson.

## Entry format

Alphabetical order. Each entry has three lines:

```
### term

- **What it is:** the definition, in one or two sentences.
- **Picture:** an everyday example to remember it.
- **Lesson:** link to the lesson where we use it.
```

## Terms

### availability

- **What it is:** the part of the requests that the system answers
  correctly. Example: 999 good answers out of 1,000 requests = 99.9%.
- **Picture:** a shop that is open when you arrive.
- **Lesson:** [01 · Requirements and baseline](lessons/01-requirements-and-baseline/README.md)

### dependency

- **What it is:** another system that our system needs to do its work. If
  the dependency fails, our system fails too, or works worse.
- **Picture:** a restaurant depends on its kitchen: the waiter is there,
  but there is no food.
- **Lesson:** [01 · Requirements and baseline](lessons/01-requirements-and-baseline/README.md)

### durability

- **What it is:** data that the system saved is not lost later.
- **Picture:** a bank that still has your money next year.
- **Lesson:** [01 · Requirements and baseline](lessons/01-requirements-and-baseline/README.md)

### error budget

- **What it is:** the amount of failure that an SLO allows. With 99%
  availability, the budget is 1%: 432 minutes of downtime per month.
- **Picture:** pocket money for the month: you can spend it on small things
  or lose it all in one bad day.
- **Lesson:** [01 · Requirements and baseline](lessons/01-requirements-and-baseline/README.md)

### functional requirement

- **What it is:** something the system must do. A feature or an action,
  written as "A user can ...". A test can answer yes or no.
- **Picture:** the menu of a restaurant: what you can order.
- **Lesson:** [01 · Requirements and baseline](lessons/01-requirements-and-baseline/README.md)

### latency

- **What it is:** the time between the moment a request starts and the
  moment its answer arrives.
- **Picture:** the minutes between your order and the pizza at your door.
- **Lesson:** [01 · Requirements and baseline](lessons/01-requirements-and-baseline/README.md)

### metric

- **What it is:** a number about the system that we record again and again
  over time, for example the total count of requests or of errors.
- **Picture:** the odometer of a car: it only counts up, and you compare
  two readings to know the distance.
- **Lesson:** [01 · Requirements and baseline](lessons/01-requirements-and-baseline/README.md)

### nines

- **What it is:** a short way to say an availability target by counting the
  9s: 99% is "two nines", 99.9% is "three nines", 99.99% is "four nines".
- **Picture:** each extra nine is a shop that closes ten times less often.
- **Lesson:** [01 · Requirements and baseline](lessons/01-requirements-and-baseline/README.md)

### non-functional requirement

- **What it is:** how well the system must do its work: how fast, how
  available, how durable. You measure it with a number.
- **Picture:** the service of a restaurant: the food arrives in 15 minutes,
  and it is open every day.
- **Lesson:** [01 · Requirements and baseline](lessons/01-requirements-and-baseline/README.md)

### order of magnitude

- **What it is:** the rough size of a number, counted in steps of ×10.
  2 ms and 3 ms have the same order of magnitude; 2 ms and 200 ms do not.
- **Picture:** "is the trip minutes, hours or days?", not "is it 3 hours or
  3 hours and 10 minutes?".
- **Lesson:** [01 · Requirements and baseline](lessons/01-requirements-and-baseline/README.md)

### percentile

- **What it is:** a position in a list of values sorted from small to
  large. p99 of latency = the latency that 99% of the requests do not
  pass. The result has a unit (ms), not %.
- **Picture:** sort all the pizza deliveries of a day by minutes. p90 is
  the delivery that only 1 of 10 customers waited longer than.
- **Lesson:** [02 · Latency and percentiles](lessons/02-latency-and-percentiles/README.md)

### SLA (Service Level Agreement)

- **What it is:** a promise to the customer, with a consequence if we break
  it (for example, money back).
- **Picture:** "30 minutes, or the pizza is free".
- **Lesson:** [01 · Requirements and baseline](lessons/01-requirements-and-baseline/README.md)

### SLI (Service Level Indicator)

- **What it is:** a number that we measure to know how good the service is.
- **Picture:** the clock that counts the minutes of each pizza delivery.
- **Lesson:** [01 · Requirements and baseline](lessons/01-requirements-and-baseline/README.md)

### SLO (Service Level Objective)

- **What it is:** the target for an SLI: a number and a limit. It is an
  internal goal of the team, stricter than the SLA.
- **Picture:** "95% of pizzas arrive in less than 30 minutes".
- **Lesson:** [01 · Requirements and baseline](lessons/01-requirements-and-baseline/README.md)

### tail latency

- **What it is:** the latency of the slowest requests, at the end of the
  sorted list. We read it with high percentiles: p99, p99.9.
- **Picture:** the few pizzas of the day that arrived very late. Most
  customers never see them, but those customers remember.
- **Lesson:** [02 · Latency and percentiles](lessons/02-latency-and-percentiles/README.md)

### YAGNI (You Aren't Gonna Need It)

- **What it is:** do not build something today for a problem you do not
  have yet. Build it when the problem is real.
- **Picture:** you do not buy a bus because you may have ten children one
  day.
- **Lesson:** [01 · Requirements and baseline](lessons/01-requirements-and-baseline/README.md)
