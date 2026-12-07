# Backlog index

Every item in `docs/backlog/`, highest priority first. Each one is a proposal, not a requirement. When
you add, ship or delete an item, update this list.

| Priority | Meaning |
|---|---|
| **P1** | A crash, data loss or other user-visible fault. Do it next. |
| **P2** | Wrong or confusing behaviour, or something users need now. |
| **P3** | A worthwhile feature or cleanup with no pressure on it. |
| **P4** | Only worth doing once a concrete need appears. |

| Priority | Item | Kind | Effort | Why this priority |
|---|---|---|---|---|
| P4 | [Remove the deprecated `TTSDiagnosis` alias](remove-tts-diagnosis-alias.md) | Cleanup | Small | Only after sonora-mcp has adopted the release with `ExtensionDiagnosis` |
| P3 | [Show the hub's failure reasons](play-failure-reason.md) | Feature | Small | The hub now says what to do next (HUB-042, HUB-044); the CLI prints only the status and `detail`, and sonora-mcp waits for the typed reason |
