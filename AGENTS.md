# ShopYou 開發指南

> **語言註記：** 本文件以及相關 AI 指引、OpenSpec、superpowers 工作紀錄皆以繁體中文撰寫。技術術語、版本編號、命令、API 與檔案路徑保留原文。

## 真實來源

- 產品、架構、安全性、多租戶與資料規則：[README.md](README.md)。
- 已生效的 capability 規格：`openspec/specs/`；進行中的實作提案與驗證需求：`openspec/changes/`。
- 儲存庫層級的 AI 工作流程：本文件。較特定的 `.github/instructions/` 文件只適用於其符合的路徑。

當要求與 README 或 OpenSpec 衝突時，必須先停止並釐清，再修改程式碼。

## 基礎設定

- Goravel v1.18.1，Go 工具鏈由固定版本的 `golang:1.26.12` Docker image 定義。
- MariaDB 11.4 是預設的本機與初始正式環境後端。
- `DB_CONNECTION=mariadb` 為預設值。`cloud_sql_mysql` 僅透過環境設定預留，直到獨立的整合與移轉提案通過前都不得啟用。
- 資料庫 cache、queue 與 session 狀態使用相容 MariaDB 的儲存方式；禁止使用 Redis。
- 禁止資料庫外鍵約束。
- `init-goravel-project` foundation change 不包含 authentication、商業領域 migrations、AdminLTE、storefront theme、外部服務整合或 Cloud Run 部署；後續已核准 OpenSpec change 可逐項加入這些能力。

## 僅限 Docker 的命令

所有專案操作都必須透過 `make` 執行；不得直接在主機執行 Go 或 MariaDB：

- `make up`、`make down`、`make restart`、`make logs`
- `make migrate`、`make seed`
- `make test`、`make fmt`、`make lint`
- `make shell`
- `make reset CONFIRM_RESET=reset-all-data` 是唯一會清除資料的流程，且必須提供原樣 token。

## 架構

- HTTP handlers 位於 `app/http/controllers/`。
- 應用程式行為位於 `app/services/`。
- 由環境變數驅動的應用程式設定位於 `config/`。
- routes 在 `routes/` 註冊。
- 資料庫 migrations 與 seeders 位於 `database/`。
- feature、integration 與 infrastructure tests 位於 `tests/`。

endpoint 必須保持精簡。不得在回應或日誌中揭露資料庫查詢、連線字串、credentials 或底層健康檢查錯誤。

## 測試與品質

- 採用測試驅動開發：實作前先撰寫聚焦測試並觀察其失敗。
- 透過真實的 `mariadb-test` service 測試 MariaDB 行為；測試不得使用開發資料庫。
- 測試必須具決定性，且只能清理測試資料庫狀態。
- 完成前必須執行 `make fmt`、`make test` 與 `make lint`。
- 保留 `Dockerfile`、`Makefile`、`.golangci.yml` 與 CI 中的固定版本。

## AI 模型與 token 成本

- 主要規劃、架構判斷與複雜除錯預設使用 MAI Code 2。
- 可獨立分派、步驟明確、重複性高或簡單的執行任務，優先使用 MAI Code 2 FLASH，以降低 token 與執行成本。
- 先縮小讀取範圍、重用既有搜尋結果並平行處理獨立檢查；避免重複掃描整個 repository。
- 優先執行涵蓋變更的最小測試、fmt 與 lint；只有目標驗證不足時才擴大範圍。
- 節省成本不得省略需求確認、必要測試、安全檢查、錯誤處理或完成前驗證。
- 遇到工具或模型不支援 FLASH 時，使用可用的低成本模型或直接執行；不得為了模型偏好增加重複工作。

## OpenSpec 工作流程

- 新功能及大型架構或資料變更必須使用 OpenSpec。
- 實作前必須保有有效的 proposal、design、delta specification 與 tasks。
- 若提案會變更多租戶、正式環境資料庫供應商、部署或資料搬移，必須取得明確的人工作業核准，並記錄 rollback plan。
- 不變更已接受行為的文件或設定小幅修正，可以使用輕量修正流程。

## Git 政策

- 必須在 feature branch 工作，不得直接修改 `main`。
- 相關驗證通過後才進行聚焦提交。
- 未經許可不得改寫共享歷史、amend、push 或 merge。
- 只提交真實行為與文件；不得提交 `.env`、token、credentials、正式環境資料或個人資訊。

## 僅限人工作業

在正式環境 migration、正式環境切換 Cloud SQL、破壞性資料清理、secret rotation、發布、push 共享 branch、merge 或部署前，必須取得人工作業核准。
