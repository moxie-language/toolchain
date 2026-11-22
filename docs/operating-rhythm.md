# Operating Rhythm — moxie

Status: current as of 2026-11-22. Review when fior and musiquay are complete.

moxie is not on anyone's clock. It is the part-time thing, and it feeds the
NLnet application. The paid commitments come first.

## Commitments, in order

| when | what |
| --- | --- |
| Mon–Tue | **fior** (commitment) |
| Wed–Fri | **musiquay** (commitment) |
| Sat | **blake-swap** polish — first priority until it ships |
| Sun | blake-swap if unfinished, otherwise moxie |
| weekends after blake-swap ships | moxie, unrestricted |

Workday hours are 09:00–17:00. 12:00–13:00 is break and/or the moxie check.
After 17:00 is catch-up on whatever the day displaced. Weekends are the deep
blocks: flow-state rewrites belong there, not in a weekday evening.

This table holds until fior and musiquay are completed, then it is revisited.

## The check

Every couple of hours, read the status line: stage, gate, last comparison,
elapsed, next action. That is the whole check, and it is read-only.

## Stall policy

A stall is: no change in the status line since the last check, or a failed
gate. Record it — status line plus one sentence — and let it wait for the next
opening: lunch, after 17:00, or the weekend.

Do not start debugging inside a workday. The only exception is a stall that
blocks a paid commitment (the VPS, the toolchain), which gets immediate
attention because it is on someone else's clock.

The reason is the month that just happened: a five-minute check that turns into
a forty-minute fix is how moxie ate a month of paid time. The stall queue makes
the problem visible without paying for it immediately.

## NLnet

The application is moxie work with a review cycle measured in months, so it
needs its own slot inside the moxie blocks, not the leftovers.

**First action in the next moxie block: firm up the schedule for preparing the
NLnet application.** Not after the rewrite is done — the draft is what turns
the compiler from a hobby into a funded project.

## Rule 1 exception: the pipeline phase

The pipeline phase (stage two of the burn-down) exists to test parallelism, so
concurrency is the measured variable there. That is the declared exception to
Rule 1.

The long fixpoint runs go on the workhorse build host (`ssh root@workhorse`), not this machine. The laptop stays
sequential; Rule 1's memory-pressure reasoning still applies to it, and Rule 2's
1 GB per stage is the budget that bounds how many stages may be in flight.
