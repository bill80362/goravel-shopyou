# project-foundation Specification

## Purpose

提供可重現、可驗證且僅限 Docker 執行的 Goravel 與 MariaDB 開發基礎，讓後續會員、商品與交易功能沿用一致的測試、品質與 repository 約束。

## Requirements

### Requirement: 可重現的 local application foundation

系統 SHALL 提供 Docker Compose workflow，可在不使用 Redis 的情況下啟動 Goravel application、MariaDB 11.4 development database、MariaDB 11.4 test database 與 local media storage。

#### Scenario: 全新的本機啟動

- **WHEN** developer 從 fresh clone 執行已記錄的 bootstrap 與 `make up` commands
- **THEN** application 啟動
- **AND** Goravel process 在 container 內執行，而不是直接在 host 執行
- **AND** development database 僅供 application stack 使用
- **AND** test database 與 development data 隔離
- **AND** dependencies 與 images 可用後，完整 setup 在 10 分鐘內完成

### Requirement: 固定版本的 build toolchain

系統 SHALL 將 Goravel 固定為 v1.18.1、使用 Go 1.26.12 作為 build image，並使用 golangci-lint v2.16.0 進行 local 與 CI verification。

#### Scenario: Toolchain 驗證

- **WHEN** 在 local 與 CI 檢查或建置 project
- **THEN** Goravel 解析為 v1.18.1
- **AND** container builds 使用 Go 1.26.12
- **AND** linting 使用 golangci-lint v2.16.0

### Requirement: MariaDB 相容性

系統 SHALL 以 MariaDB 11.4 使用 `goravel/mysql`，並 SHALL 透過真實 integration tests 證明 migration、JSON、database queue/session、rollback 與 uniqueness 行為。

#### Scenario: 成功的相容性 round trip

- **WHEN** MariaDB integration suite 針對 clean test database 執行
- **THEN** schema setup 成功
- **AND** JSON data 在 round trip 後保持不變
- **AND** cache、queue 與 session records 可建立並查詢
- **AND** rollback 使所有 transaction changes 都不套用
- **AND** uniqueness violations 會顯示為 errors

#### Scenario: 不相容的 MariaDB 行為

- **WHEN** infrastructure compatibility test 失敗
- **THEN** test command 以 non-zero 狀態失敗
- **AND** CI 不通過
- **AND** failure 不被隱藏或 skipped

### Requirement: 可重複執行的 database setup

系統 SHALL 允許 migrations 與必要的 infrastructure seeds 依序執行兩次，且不產生 duplicate rows 或 command errors。

#### Scenario: 重複 setup

- **WHEN** 針對 clean database 各執行 `make migrate` 與 `make seed` 兩次
- **THEN** 每個 command 都成功結束
- **AND** initial seed registry 不建立虛構的 business data
- **AND** infrastructure state 仍維持有效

### Requirement: 可由環境選擇的 MySQL-compatible backend

系統 SHALL 透過 `DB_CONNECTION` 選擇作用中的 MySQL-compatible database connection，預設為 `mariadb`，並 SHALL 保留完全由 environment values 設定的 `cloud_sql_mysql` connection。

#### Scenario: MariaDB 預設值

- **WHEN** `DB_CONNECTION` 未設定或設為 `mariadb`
- **THEN** application 使用 local 或 self-hosted MariaDB connection 設定
- **AND** 不需要 Cloud SQL setting

#### Scenario: 未來選用 Cloud SQL

- **WHEN** deployment 設定為 `DB_CONNECTION=cloud_sql_mysql`
- **THEN** application 從 environment 設定解析 Cloud SQL for MySQL host/port/database/credential 或 DSN values
- **AND** business code 不需要變更 database provider
- **AND** 在 production 啟用此選項前，仍須等待獨立的 Cloud SQL integration 與 migration proposal 通過其 tests

### Requirement: Health endpoint

系統 SHALL 公開 `GET /health`，並在不洩漏 connection details 的情況下回報 database readiness。

#### Scenario: Database 正常

- **WHEN** database 接受 ping
- **THEN** `/health` 回傳 HTTP 200
- **AND** response 將 application 與 database status 都識別為 healthy

#### Scenario: Database 無法使用

- **WHEN** database 不接受 ping
- **THEN** `/health` 回傳 HTTP 503
- **AND** response 識別 unhealthy database state
- **AND** response 中不出現任何 host、credential、query 或 driver secret

### Requirement: 最小型 server-rendered application

系統 SHALL 在 `/` 公開最小型 server-rendered placeholder，並 SHALL NOT 包含 authentication 或 business-domain features。

#### Scenario: Placeholder request

- **WHEN** client 請求 `/`
- **THEN** application 回傳成功的 server-rendered response
- **AND** response 識別 ShopYou 尚未設定 business features

### Requirement: 標準 developer commands

系統 SHALL 將支援的 local operations 導向已記錄的 Make targets。

#### Scenario: 支援的 operations

- **WHEN** developer 使用 README
- **THEN** project 提供 Make targets，涵蓋 start、stop、restart、logs、migration、seed、test、lint、format、shell 與 reset
- **AND** Go、MariaDB、test、migration、seed、lint 與 formatting operations 透過 Docker Compose 執行
- **AND** destructive reset 行為需要明確 confirmation

### Requirement: Development 安全性

系統 SHALL 將 secrets、production credentials 與真實 personal data 排除在 version control 之外。

#### Scenario: 檢視 environment template

- **WHEN** 使用前檢視 repository
- **THEN** `.env` 與 local credential 檔案被忽略
- **AND** `.env.example` 只包含 placeholder values
- **AND** VS Code MCP examples 包含 environment references，而不是 secrets

### Requirement: 僅 verification 的 CI

系統 SHALL 在 GitHub Actions 執行 tests 與 linting，且不部署或變更 production resources。

#### Scenario: Pull request verification

- **WHEN** pull request 或相關 branch push 執行 CI
- **THEN** dependencies 使用 locked versions 安裝
- **AND** unit、feature 與 integration checks 執行
- **AND** golangci-lint 執行
- **AND** 不存在 deployment step

### Requirement: 排除第一階段範圍

系統 SHALL NOT 將 business-domain migrations、authentication、AdminLTE、storefront themes、external integrations、Redis 或 production deployment 納入此 foundation。

#### Scenario: 範圍 audit

- **WHEN** 檢視 first-stage change
- **THEN** 不存在任何排除的 capability
- **AND** 後續 proposals 可建立在此 foundation 上，而不移除 first-stage compatibility infrastructure
