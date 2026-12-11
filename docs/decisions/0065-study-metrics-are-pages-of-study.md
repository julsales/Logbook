# 0065. Study metrics are pages of Study

- Status: Accepted
- Date: 2026-12-11

## Context

The indicators of [0020](0020-study-indicators-per-enem-area.md) were a small panel at the end of the Study page, and showed only ENEM data. The user asked for a page with the student's metrics, in the style of a note's pages, with general metrics and ENEM metrics.

## Decision

- Study has pages, in tabs like a note: Review, General metrics and ENEM.
- General metrics cover every card and quiz outside the trash: study streak, cards, reviews, retention, mean retrievability, quiz accuracy and the reviews of the last 14 days. They need no predictive model.
- The ENEM page has what the panel of 0020 had, plus the totals. As every ENEM surface ([0025](0025-ml-features-are-downloadable-predictive-models.md)), it shows only while the ENEM model is installed.
- Metrics stay descriptive: computed on demand from the student's real use, they never drive scheduling or quiz adaptation.
