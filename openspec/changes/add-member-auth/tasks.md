# Tasks

## 1. 測試基礎與資料模型

- [x] 1.1 先新增會員 migration integration tests，覆蓋 tables／indexes 建立、migration rollback、nullable `verified_email`、provider subject uniqueness、token hash uniqueness 與 transaction rollback；驗證 `make test` 的新增 tests 先失敗。
- [x] 1.2 新增 member schema migration，建立 members、member_identities、member_tokens、member_sessions、member_rate_limits 與 member_security_events，不加入 foreign keys；驗證 migration integration tests 通過且 `make migrate` 可重跑。
- [x] 1.3 新增 Member、MemberIdentity、MemberToken、MemberSession、MemberRateLimit models／repositories 與正規化 Email helper；驗證單元／integration tests 涵蓋查詢、unique collision 與 transaction 回滾。
- [x] 1.4 新增只存在 test database 的 deterministic member fixtures 與 cleanup helpers，確認不寫入 development database；驗證 `make test` 無跨 test member state。

## 2. Email 驗證與帳號密碼

- [x] 2.1 先新增 token 與密碼規則單元 tests，覆蓋高熵 token、只保存 hash、8 碼英數密碼、過期、撤銷與單次使用；驗證 tests 先失敗。
- [x] 2.2 實作 token service、MailSender interface、Goravel mail adapter 與測試 fake；驗證資料庫不保存 raw token，fake mail 可檢查驗證與重設連結。
- [x] 2.3 實作 Email 註冊、驗證與驗證信重送 service／controllers／routes；驗證有效註冊、無效輸入、過期或重複 token、60 秒與每日 5 次限制。
- [x] 2.4 實作 Email／密碼登入、密碼重設、密碼變更與無差別錯誤回應；驗證 unknown email、錯誤密碼、重設 token 一次性及變更後 Session 撤銷。
- [x] 2.5 新增繁體中文註冊、登入、驗證結果、密碼重設 request／confirm 與狀態頁模板；驗證 feature tests 回應 200／302、CSRF 與驗證訊息，不含敏感欄位。

## 3. Session 與反濫用

- [x] 3.1 先新增 Session policy tests，覆蓋一般 2 小時、remember 30 天、登出、停用、密碼變更後撤銷其他 Session；驗證 tests 先失敗。
- [x] 3.2 實作 member session metadata service、middleware 與 guest／member route guards；驗證有效 Session 可載入會員，過期或 revoked metadata 立即銷毀 application session。
- [x] 3.3 實作 MariaDB rate limiter 與 clock／atomic 併發測試，涵蓋每 IP 註冊 5 次、登入 10 次失敗鎖 15 分鐘及成功登入清除；驗證兩個並發請求不超過最後配額。
- [x] 3.4 將 rate limit 與 Session wiring 套用至註冊、登入、驗證信重送與受保護 routes；驗證鎖定期間正確密碼也拒絕且回應不揭露會員存在。
- [x] 3.5 更新 `.env.example` 與 environment-driven config 的 Session、token validity、rate limit 預設值，並在 `README.md` 的 member auth 使用章節記錄預設行為；驗證 infrastructure secret／placeholder tests 通過。

## 4. reCAPTCHA v3 與外部 provider 邊界

- [x] 4.1 先新增 RecaptchaPolicy tests，覆蓋未授權不載入、action 關閉不驗證、缺 key 不可開啟、低分拒絕、invalid token 拒絕及 timeout fail open；驗證 tests 先失敗。
- [x] 4.2 實作 `RecaptchaVerifier`、`RecaptchaPolicy`、Google adapter 與固定 timeout 的 HTTP client；驗證 logs／events 不含 token、Secret Key 或驗證 URL query secrets。
- [x] 4.3 將 reCAPTCHA gate 套用至註冊與 Email 登入頁／後端 action，LINE Login 必須完全跳過；驗證 fake provider call count 與頁面 script 載入條件。
- [x] 4.4 新增 reCAPTCHA 設定 placeholders（Site Key、Secret Key、授權、action 開關、threshold）與本機停用預設；驗證 infrastructure tests 禁止 production secret 與確保模組授權前不可啟用。

## 5. LINE Login 與會員身分

- [x] 5.1 先新增 LINE provider unit／feature tests，覆蓋 authorization redirect、state／nonce、過期或重放 callback、provider error 及 redirect secret exposure；驗證 tests 先失敗。
- [x] 5.2 實作 LINE OAuth provider adapter、state／nonce 單次 state management 與 callback routes；驗證無有效 state 時不建立 member、identity 或 Session。
- [x] 5.3 實作 provider identity 查找、LINE-only 新會員、Email 回傳時的 pending verification 與既有 verified member 綁定；驗證相同 Email 未驗證時不合併，完成驗證後才進入同一 member ID。
- [x] 5.4 實作 LINE identity 的測試 fake、兩個並發 binding 的 unique conflict 與 transaction rollback；驗證 MariaDB integration tests 不出現兩位會員共用同一 provider subject。
- [x] 5.5 更新會員頁顯示已綁定 provider、未驗證 Email 與補填手機／Email 提示；驗證缺資料的 LINE 會員不可宣告具購買資格。

## 6. 個人資料、停用與匿名化

- [x] 6.1 先新增 member identity feature tests，覆蓋 profile 更新、Email change pending、密碼 re-auth、停用／重啟與 audit event；驗證 tests 先失敗。
- [x] 6.2 實作 profile、pending Email 變更、密碼變更、停用與重啟 services／controllers／routes；驗證停用會員所有 Session 失效，重啟後原 Email 與 identity 保留。
- [x] 6.3 實作 `MemberDeletionBlocker` contract、密碼或 LINE re-auth、不可逆匿名化及 Session／token／identity 清除；驗證 blocker 拒絕、Email 釋出與既有歷史 member ID 保持匿名。
- [x] 6.4 實作 member security event repository 與不洩漏 sensitive values 的 logs；驗證 password、raw token、Secret Key、LINE token 與 reCAPTCHA token 均未出現在 DB event 或 log。
- [x] 6.5 建立 profile／刪除確認 SSR 頁面與繁體中文警示；驗證 Email 會員以密碼確認、LINE-only 會員需完成 provider re-auth。

## 7. 整體驗證與交付

- [x] 7.1 執行 `make fmt`，驗證 Go source 皆為 gofmt 格式。
- [x] 7.2 執行 `make test`，驗證 feature、integration、infrastructure tests 全部通過，包含秘密不外洩、SQLite 未取代 MariaDB 與外部 fake determinism。
- [x] 7.3 執行 `make lint`，驗證固定版 golangci-lint 通過且沒有新增未處理錯誤。
- [x] 7.4 依 `make up`、migration、seed 與 `/health` 跑一次 Docker smoke flow，驗證 member auth change 未破壞 foundation command contract。
- [x] 7.5 更新 `README.md` 的會員功能、環境設定、測試與目前狀態，並將 OpenSpec tasks 全數核對；驗證文件命令與實作一致。

## Workflow follow-up

- 完成 code review 與 OpenSpec validation 後，封存此 change 並同步 delta specs 至主規格。
- 驗證封存目錄、active changes、主規格與 README 狀態一致後才 merge。
