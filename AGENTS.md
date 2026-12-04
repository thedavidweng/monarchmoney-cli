# monarchmoney-cli

Go/Cobra CLI (`monarch`) for querying and safely automating Monarch Money financial data, backed by a local SQLite archive and one-way hledger backup.

- Run `mise run gate` before every push (`hk.pkl` enforces this on `pre-push`).
- Keep this single root `AGENTS.md`; never add `CLAUDE.md`, `GEMINI.md`, `.cursorrules`, `.windsurfrules`, or `.clinerules`.
- Standards baseline: `thedavidweng/home` (`docs/standards.md`).
- Safety gates: mutations honor `--read-only`, `--dry-run`, `--confirm`, and JSONL audit logging; see [GLOSSARY.md](GLOSSARY.md) for domain terms.
- Local guides: [engineering](docs/agents/engineering.md) · [testing](docs/agents/testing.md) · [workflow](docs/agents/workflow.md) · [CLI safety](docs/agents/cli-safety.md).
- Skills (reference only; install project-level via `npx skills add <pkg> -a codex`): `mattpocock/skills` (engineering/review), `emilkowalski/skills` (design/UI/motion), `thedavidweng/skills` (maintenance).
