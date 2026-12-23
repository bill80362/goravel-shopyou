# member-identity Specification

## Purpose

定義 ShopYou 會員單一身分、Email 與 LINE identity 的安全綁定、帳號狀態及個人資料生命週期，避免重複會員與不可逆的身分混淆。

## Requirements

### Requirement: 單一會員身分

系統 SHALL 以單一會員主體保存登入、個人資料與後續訂單身分；每個外部 provider identity SHALL 最多綁定一位會員，會員同時可擁有 Email 與 LINE 登入方式。

#### Scenario: 會員擁有多種登入方式

- **WHEN** 同一會員已完成 Email 與 LINE identity 綁定
- **THEN** 任一登入方式進入同一會員身分
- **AND** 不建立重複會員

#### Scenario: Provider identity 已被其他會員使用

- **WHEN** LINE subject 已綁定其他會員
- **THEN** 綁定請求被拒絕
- **AND** 目前會員與已綁定會員均不被修改

### Requirement: 已驗證 Email 唯一性

系統 SHALL 將 Email 正規化後確保已驗證 Email 全站唯一，並 SHALL 以資料庫約束防止並發驗證產生重複；未驗證 token 或 provider 回傳的 Email SHALL NOT 被視為唯一 Email 所有權證明。

#### Scenario: 兩個會員同時驗證相同 Email

- **WHEN** 兩個會員幾乎同時完成相同正規化 Email 的驗證
- **THEN** 僅一筆驗證成功
- **AND** 另一筆不改變 Email 驗證狀態

#### Scenario: LINE 回傳已存在 Email

- **WHEN** LINE OAuth 回傳的 Email 已由另一位已驗證會員使用
- **THEN** 系統不立即合併或綁定
- **AND** 系統啟動對該 Email 的所有權驗證流程

### Requirement: LINE identity 綁定與合併

系統 SHALL 只在會員完成該 Email 驗證後，才將既有 Email 會員與 LINE identity 綁定；自動合併 SHALL 保留原會員 ID，且不得把兩位會員的歷史資料寫入錯誤身分。

#### Scenario: 已驗證 Email 的既有會員完成 LINE 綁定

- **WHEN** LINE callback 的 provider identity 尚未使用且其 Email 驗證流程完成
- **THEN** LINE identity 綁定至既有會員
- **AND** 後續 LINE Login 進入該會員

#### Scenario: 未完成 Email 驗證

- **WHEN** LINE identity 的 Email 與既有會員相同，但驗證尚未完成
- **THEN** 系統不得自動合併
- **AND** callback 不改變既有會員的 provider bindings

#### Scenario: 新 LINE 會員缺少 Email

- **WHEN** LINE 未回傳 Email 且找不到已綁定會員
- **THEN** 系統建立可登入但未具購買資格的會員
- **AND** 會員須在購買前補填並驗證 Email

### Requirement: LINE 會員補齊資料

系統 SHALL 允許 LINE 會員在完成登入前後僅使用 provider 提供的姓名建立 Session，並 SHALL 在建立訂單前要求姓名、手機與已驗證 Email 齊備。

#### Scenario: LINE 會員進入非購買功能

- **WHEN** LINE 會員尚缺手機或 Email
- **THEN** 會員可登入及瀏覽不需購買資格的功能
- **AND** 不得被判定為具備購買資格

#### Scenario: LINE 會員補齊並驗證 Email

- **WHEN** 會員補填手機與有效 Email 並完成 Email 驗證
- **THEN** 會員具備後續 checkout 的身份與聯絡資格

### Requirement: 會員個人資料管理

系統 SHALL 允許啟用會員查看並更新姓名、手機、生日、性別與可選密碼；Email 變更 SHALL 先驗證新 Email，驗證前不取代既有登入 Email。

#### Scenario: 更新非敏感個人資料

- **WHEN** 啟用會員提交有效姓名、手機、生日或性別
- **THEN** 系統保存更新
- **AND** 不改寫歷史訂單快照

#### Scenario: 變更 Email

- **WHEN** 會員要求變更 Email
- **THEN** 系統先寄送驗證連結至新 Email
- **AND** 驗證完成前既有已驗證 Email 維持作用

#### Scenario: 會員輸入目前密碼確認變更

- **WHEN** 會員變更密碼但未提供正確目前密碼
- **THEN** 密碼不更新
- **AND** Session 不失效

### Requirement: 會員停用與重啟

系統 SHALL 支援停用與重啟會員；停用 SHALL 阻止登入、建立新 Session 及後續新訂單資格，但 SHALL NOT 刪除既有歷史資料。

#### Scenario: 停用啟用中的會員

- **WHEN** 會員被停用
- **THEN** 所有現有 Session 失效
- **AND** 新登入與新訂單資格被拒絕

#### Scenario: 重啟會員

- **WHEN** 停用會員被重新啟用
- **THEN** 會員可重新登入
- **AND** 已驗證 Email 與 provider bindings 維持不變

### Requirement: 會員帳號刪除與匿名化

系統 SHALL 只在沒有進行中訂單、退貨或未結案退款時允許會員刪除；刪除成功後 SHALL 停用帳號並不可逆匿名化直接個資、釋出 Email 供新會員使用，同時保留法定歷史資料。

#### Scenario: 有阻擋中的交易流程

- **WHEN** 會員刪除帳號時存在進行中訂單、退貨或未結案退款
- **THEN** 刪除被拒絕
- **AND** 系統說明須等待所有相關流程結案

#### Scenario: 可刪除帳號確認

- **WHEN** 會員無交易阻擋並使用正確密碼確認刪除
- **THEN** 會員被停用
- **AND** 姓名、電話、Email、生日、性別等會員 capability 儲存的直接個資被不可逆匿名化
- **AND** Session、token 與 provider identity 全部失效
- **AND** 未來登入與購買資格失效
- **AND** 原 Email 可供新會員重新註冊

#### Scenario: LINE-only 會員提出刪除

- **WHEN** 沒有密碼的 LINE 會員確認刪除
- **THEN** 系統 SHALL 要求重新完成有效 LINE 身分驗證
- **AND** 驗證成功後才執行停用與匿名化

#### Scenario: 歷史交易資料

- **WHEN** 會員帳號成功刪除
- **THEN** 訂單、發票、退款與帳本保留至各自保存期限
- **AND** 這些紀錄不再包含可直接識別原會員的個資

### Requirement: 會員操作可追溯

系統 SHALL 記錄密碼變更、Email 變更、provider 綁定、停用、重啟、刪除與匿名化的結果、操作者與時間，但 SHALL NOT 記錄密碼、token、Secret Key 或 provider access token。

#### Scenario: 成功變更安全資料

- **WHEN** 會員成功變更密碼或 Email
- **THEN** 稽核紀錄包含事件、操作者、結果與時間
- **AND** 不包含敏感憑證

#### Scenario: 拒絕 LINE 綁定

- **WHEN** LINE identity 綁定因衝突或驗證失敗而被拒絕
- **THEN** 系統記錄失敗原因分類
- **AND** 不記錄 provider token
