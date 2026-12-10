# Runtime Diagnostics Decisions

Reproduce the symptom and trace the affected path before changing hardware behavior. For instrumentation work, record the hypothesis, signals, opt-in mechanism, sampling, and test plan in a dated `YYYY-MM-DD-<symptom>.md` record.

Keep logs bounded, disabled by default, and on stderr or an injected logger. Use emulated ticks or frame numbers where relevant. Sample CPU traces, log input transitions, and aggregate hot-path audio counters for reporting outside callbacks. Omit private paths, ROM contents, save data, and secrets.

Verify silence by default, useful output when enabled, race safety for concurrent counters, and unchanged emulated behavior and timing. Record commands, observations, and uncertainty in the same decision record.
