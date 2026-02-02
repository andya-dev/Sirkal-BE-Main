schedule (n_001)
   ↓ main
postgres_query (n_002)
   ↓ main
if users > 0? (n_003)
   ├─ true ──► split_in_batches (n_004)
   │              ├─ item ──► send_email_batch (n_005) ──► merge (n_007)
   │              └─ done ────────────────────────────────┘
   ├─ false ──► send_slack_alert (n_009) ──► log (n_010)
   └─ error ───────────────────────────────────────────────┘
                     ↓
                  send_slack_summary (n_006) ──────────────┘
                     ↓
                   merge (n_007)  ← waits for email path + slack
                     ↓ main
              send_summary_email (n_008)