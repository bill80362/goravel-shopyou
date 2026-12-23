# 初始化 Goravel 專案

> **語言註記：** 這些 OpenSpec/superpowers/AI 工作紀錄使用繁體中文；技術術語、版本、命令、API 與檔案路徑保留原文。

## 原因

ShopYou 目前已有需求，但尚無應用程式、本機環境、測試或 repository 自動化。專案需要可重現的基礎，才能安全加入 authentication 或 commerce 功能。

## 變更內容

- 使用 Go build image 1.26.12 建立 Goravel v1.18.1 應用程式。
- 新增 Docker Compose services，涵蓋 app、MariaDB 11.4 development database、隔離的 test database 與本機 media storage。
- 使用 MariaDB 驗證官方 Goravel MySQL driver 的 migrations、JSON fields、以資料庫為基礎的 jobs/session tables 與 transactions。
- 新增以資料庫為基礎的 `/health` endpoint，以及最小型 server-rendered placeholder page。
- 新增可重複執行的 Make targets，涵蓋 lifecycle、migrations、seeds、tests、formatting、linting 與 logs。
- 固定 formatting 與 lint tooling，並新增只執行 tests 與 linting 的 CI。
- 新增 `.env.example`、OpenSpec 與 VS Code/Copilot development 設定。
- 保留可由環境選擇的 `mariadb` 與 `cloud_sql_mysql` connections，使未來遷移至 Cloud SQL 時不必變更 business code。
- 在根目錄 README 記錄可於 10 分鐘內完成首次執行的 Quick Start。

## 範圍

範圍內：

- 專案與 dependency 初始化。
- Local development 與 test infrastructure。
- 基礎 application 設定與 database 相容性證明。
- Developer 與 AI tooling 設定。
- CI quality gates。
- 可重複執行的 smoke 與 infrastructure tests。

範圍外：

- Business-domain migrations 或 models。
- Member 或 administrator authentication。
- AdminLTE 或 storefront themes 與 asset builds。
- Payment、logistics、invoice、notification、MCP 或其他外部 integrations。
- Redis 或任何其他 cache/queue infrastructure。
- Cloud Run deployment、production migration jobs、backups 或 monitoring。
- 啟用 Cloud SQL、安裝 Cloud SQL connector 或遷移 production data。

## 受影響區域

- 根目錄 application 檔案與 Go 設定。
- Database migration 與 seed infrastructure。
- Docker 與 Make 自動化。
- Test 與 CI 設定。
- Repository policy 與 AI/Copilot 指引。
- 根目錄 setup 文件。

## 風險

- `goravel/mysql` 並非官方支援的 MariaDB 組合。
- Goravel v1.18.1 的目標 Go 版本為 1.25，而 build image 使用 Go 1.26.12。
- 以資料庫為基礎的 sessions 與 jobs 在 MariaDB 上的失敗情況可能不同於 MySQL。
- 由於 workspace 尚未是 Git repository，因此需要 repository initialization 步驟。

## 驗收標準

- 依照 README commands 從 fresh clone 啟動，並在 10 分鐘內讓 `/health` endpoint 回應。
- `/health` 確認 database connectivity，並在無法連線至資料庫時回傳非成功回應。
- Development 與 test databases 彼此分離，且均使用 MariaDB 11.4。
- 應用程式可連續執行 migrations 與 seeds 兩次而不發生錯誤。
- Smoke tests 涵蓋 root page、health endpoint、JSON round-trip、job table、session table、rollback 與 MariaDB-specific 相容性。
- `go test ./...` 與固定版本的 `golangci-lint` 在本機與 GitHub Actions 中均通過。
- `.env` 與真實 credentials 均被忽略，且 `.env.example` 只包含 placeholders。
- 不加入 Redis service、Cloud Run deployment、authentication 或 business-domain table。
- Cloud SQL 僅由 environment 設定表示；`DB_CONNECTION=mariadb` 仍是預設值。

## 相依項目

- Docker Desktop 或相容的 Docker runtime。
- 可存取 Goravel v1.18.1 Go module source 與官方 installation template。
- 初次拉取 dependencies 與 images 時可存取網際網路。

