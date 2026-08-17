Detector Notes

This service uses an online anomaly detector designed for network flow summaries:

Signals
- Z-score of bytes_in, bytes_out, packets, duration (Welford online mean/variance)
- Rare destination port boost (non-common ports are weighted higher)
- IP novelty: first-seen source/destination gets a small boost
- EWMA-based source activity to flag bursts
- External-to-internal sensitive ports get an additive boost

Scoring
- Base score is a bounded sum of absolute z-scores with dampening on packets/duration
- Heuristic bonuses add to the base score
- Default anomaly threshold is 7.0 (tunable via env)

Operational Guidance
- Warm-up: During initial cold start, more events may be marked near-threshold; allow baseline to stabilize
- Segmentation: Consider separate service instances per environment or VLAN to avoid mixing baselines
- Persistence: Current implementation keeps state in-memory. Persist and reload stats for long-lived learning if needed
- Feedback: Triaging alerts (ack/resolved) can be exported to guide more advanced models in the future
