# 任務

> **語言註記：** 這些 OpenSpec/superpowers/AI 工作紀錄使用繁體中文；技術術語、版本、命令、API 與檔案路徑保留原文。

- [x] 初始化 Git repository 並建立 `feat/init-goravel-project` branch，且不改寫無關檔案。
- [x] 建立 Goravel v1.18.1 Go application 並固定版本。
- [x] 新增 Docker Compose、固定版本的 build images、MariaDB development/test services 與 local media storage。
- [x] 新增 environment-driven 設定與安全的 `.env.example`。
- [x] 保留可由環境選擇的 MariaDB 與 Cloud SQL for MySQL connections，但不啟用 Cloud SQL。
- [x] 新增可重複執行的 migrations、infrastructure seed registration、database cache/queue/session 支援與相容性檢查。
- [x] 新增 `/`、`/health` 與 database health 行為，並附上 tests。
- [x] 新增 Make targets，涵蓋已核准的 lifecycle、verification 與 log commands。
- [x] 固定 `gofmt` 與 golangci-lint v2.16.0，供本機與 CI 使用。
- [x] 新增 GitHub Actions 的 tests 與 linting verification。
- [x] 新增 `AGENTS.md`、Copilot instructions/prompts/skills 與 VS Code 設定。
- [x] 新增根目錄 README Quick Start 與 troubleshooting 說明。
- [x] 驗證 migration 與 seed 的 idempotency、真實 MariaDB 相容性，以及 10 分鐘內完成 fresh-clone flow。

