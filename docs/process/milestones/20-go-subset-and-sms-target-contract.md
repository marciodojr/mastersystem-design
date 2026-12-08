# M20 process record — Go subset and SMS target contract

## Work completed

1. Reviewed the roadmap and M19 publication record. M20 was the earliest incomplete milestone and its release dependency was satisfied.
2. Followed the Architecture, Milestone Planner, ROM Development, and Roadmap Tracker guidance in the primary session. Compared the existing M14 and M18 decisions, the emulator timing and peripheral interfaces, and the v1.2 startup and linker layout. Recorded the [Go target hardware and ABI decisions](../../hardware-decisions/20-go-rom-target.md).
3. Created the [dedicated milestone plan](../../milestones/20-go-subset-and-sms-target-contract.md) and [Go ROM contract](../../rom-development/20-go-rom-contract.md). Reviewed the Go specification for integer and constant behavior. The Zilog manual is named as the independent instruction reference. Its PDF could not be retrieved during this session, so M21 must cross-check the final instruction fixtures against the reference or an independent encoder before relying on them.
4. Reviewed the three M20 checklist items against the decision records. The language rules cover source inputs, initialization, overflow, and diagnostics. The target covers vectors, storage, calling convention, and asset layout. The contract maps every maintained demo to an observable test and includes positive and negative backend fixtures.

## Verification and handoff

Checked related Markdown links, roadmap numbering and dependency state, and whitespace. The deliverables define design and acceptance tests. No compiler, ROM, or desktop behavior changed during M20. Stack diagnostics, instruction encodings, and the first bootable Go sample are implementation evidence for M21. M24 owns migration of the active user instructions and removal of SDCC.
