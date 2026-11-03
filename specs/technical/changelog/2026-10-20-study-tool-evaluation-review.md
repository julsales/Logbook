# Study-tool evaluation review corrections — 2026-10-20

Installed allowlisted models are evaluated only when the existing hardware recommendation marks them compatible. Oversized installed models are reported as `hardware_incompatible`, avoiding warm-up and measured requests outside the evaluation contract.

Reports now distinguish a global protocol ranking across evaluated models from the best individual model/protocol pair. The existing measured runs are retained and reprocessed without running model inference again; the production default remains `structured_schema`.
