# Chat generation controls — 2026-10-25

Issue #91 adds immediate generation feedback and Stop to both chats on top of PR #136. The user confirmed that intentional steering must remain available. A shared hook guards synchronous duplicate submission, tracks terminal events that precede the start response, and cancels late-starting or abandoned jobs. Completion of an older run cannot finish the newer indicator. Existing safety filtering and token-delivery timing are unchanged.
