# member-authentication Specification

## Purpose

定義 ShopYou 會員建立 Session、完成 Email 驗證、重設密碼與抵禦自動化濫用的可觀察契約，讓後續購買流程可一致判斷會員資格。

## Requirements

### Requirement: Email 與密碼註冊

系統 SHALL 允許訪客以格式有效且經正規化的 Email、至少 8 碼且包含英文字母與數字的密碼、姓名及手機註冊會員，生日與性別 SHALL 為選填；輸入不符時不得建立會員。

#### Scenario: 有效資料完成註冊

- **WHEN** 訪客提交有效 Email、密碼、姓名與手機
- **THEN** 系統建立未驗證 Email 的會員
- **AND** 系統建立登入 Session
- **AND** 系統寄送具時效且單次使用的 Email 驗證連結

#### Scenario: 密碼不符合規則

- **WHEN** 密碼少於 8 碼或缺少英文字母或數字
- **THEN** 註冊被拒絕
- **AND** 回應不得包含密碼或散列值

#### Scenario: Email 尚未驗證

- **WHEN** Email 未驗證的會員登入
- **THEN** 會員可使用不需購買資格的會員功能
- **AND** 系統公開該會員「Email 尚未驗證」狀態供後續交易流程判斷

### Requirement: Email 驗證

系統 SHALL 使用具時效、綁定單一會員與 Email 且只能成功使用一次的 token 完成驗證；完成後 SHALL 將該 Email 的驗證狀態設為永久有效，直到 Email 變更。

#### Scenario: 有效驗證連結

- **WHEN** 會員在有效期內使用尚未使用的驗證連結
- **THEN** 對應 Email 被標記為已驗證
- **AND** token 立即失效

#### Scenario: 重複或過期驗證

- **WHEN** 驗證 token 已使用、已撤銷或已過期
- **THEN** 驗證被拒絕
- **AND** 系統不修改會員 Email 狀態

#### Scenario: 會員已可購買

- **WHEN** 會員已登入且 Email 已驗證
- **THEN** 系統將會員判定為具備後續 checkout 所需的身份資格

### Requirement: 驗證信重送限制

系統 SHALL 對同一未驗證會員限制驗證信重送，連續兩次重送 SHALL 至少間隔 60 秒，每日 SHALL 最多 5 次，並不得洩漏帳號是否存在。

#### Scenario: 重送過於頻繁

- **WHEN** 會員在上次寄送後 60 秒內再次要求驗證信
- **THEN** 新郵件不寄出
- **AND** 回應提示稍後重試

#### Scenario: 達到每日上限

- **WHEN** 同一會員當日已寄送 5 封驗證信
- **THEN** 後續重送被拒絕到重設窗口

#### Scenario: 未知 Email 要求重送

- **WHEN** 送出重送請求的 Email 不存在
- **THEN** 對外回應與已知未驗證 Email 一致
- **AND** 系統不建立或洩漏會員資料

### Requirement: Email 與密碼登入

系統 SHALL 允許啟用中的會員以 Email 與密碼建立 Session，登入失敗 SHALL 使用無差別錯誤訊息，且停用會員 SHALL NOT 能登入。

#### Scenario: 正確憑證登入

- **WHEN** 啟用會員提交正確 Email 與密碼
- **THEN** 系統建立新的會員 Session
- **AND** 登入失敗計數被清除

#### Scenario: 錯誤憑證

- **WHEN** Email 或密碼不正確
- **THEN** 登入被拒絕
- **AND** 回應不透露 Email 是否存在

#### Scenario: 停用會員登入

- **WHEN** 停用會員提交有效憑證
- **THEN** 登入被拒絕
- **AND** 不建立 Session

### Requirement: 登入失敗鎖定

系統 SHALL 依「正規化帳號識別＋IP」累計失敗登入，預設連續 10 次失敗後暫時鎖定 15 分鐘；成功登入 SHALL 清除該組合的失敗狀態。

#### Scenario: 達到鎖定門檻

- **WHEN** 同一帳號識別與 IP 連續失敗 10 次
- **THEN** 後續登入在 15 分鐘內被拒絕
- **AND** 回應僅提示稍後再試

#### Scenario: 鎖定期間成功重試前先拒絕

- **WHEN** 鎖定期間內提交正確密碼
- **THEN** 登入仍被拒絕
- **AND** 鎖定到期前不清除鎖定

#### Scenario: 登入成功清除失敗

- **WHEN** 未鎖定的會員成功登入
- **THEN** 該帳號識別與 IP 的失敗計數清除

### Requirement: 註冊頻率限制

系統 SHALL 限制每個 IP 每小時最多成功或嘗試註冊 5 次，並採計失敗與成功提交，避免重設錯誤欄位繞過限制。

#### Scenario: 達到註冊上限

- **WHEN** 同一 IP 在一小時內已嘗試註冊 5 次
- **THEN** 後續註冊不建立會員
- **AND** 回應提示稍後重試

### Requirement: 密碼重設

系統 SHALL 提供 Email 密碼重設流程；重設連結 SHALL 具時效、綁定會員且單次使用，成功後 SHALL 使舊連結與同一會員其他 Session 失效。

#### Scenario: 要求重設未知 Email

- **WHEN** 使用者對未知 Email 要求重設密碼
- **THEN** 對外回應與已知 Email 一致
- **AND** 不寄送含會員資料的郵件

#### Scenario: 成功重設密碼

- **WHEN** 會員以有效 token 提交符合規則的新密碼
- **THEN** 密碼更新
- **AND** token 失效
- **AND** 該會員其他 Session 失效

#### Scenario: 重設 token 重複使用

- **WHEN** 已成功使用的 token 再次提交
- **THEN** 密碼不更新
- **AND** 系統提示連結無效

### Requirement: 會員 Session policy

系統 SHALL 使用資料庫 Session 保存登入狀態；一般會員 Session 閒置 2 小時過期，選擇記住我後 SHALL 延長為 30 天，登出或密碼變更 SHALL 使對應 Session 失效。

#### Scenario: 一般 Session 閒置逾時

- **WHEN** 一般登入 Session 超過 2 小時未活動
- **THEN** 後續受保護請求被視為未登入

#### Scenario: 記住我 Session

- **WHEN** 會員登入時選擇記住我
- **THEN** Session 可保存至最後活動後 30 天
- **AND** cookie 保持 HttpOnly 且不暴露於 client JavaScript

#### Scenario: 登出

- **WHEN** 會員登出
- **THEN** 目前 Session 失效
- **AND** 受保護頁不得再使用該 Session

#### Scenario: 變更密碼撤銷其他 Session

- **WHEN** 會員成功變更密碼
- **THEN** 除目前可保留的 Session 外，其他 Session 全部失效

### Requirement: LINE Login OAuth

系統 SHALL 以 state 驗證 LINE Login callback 並拒絕重放，OAuth 交易失敗 SHALL 不建立或綁定會員身分；LINE Login SHALL NOT 套用 reCAPTCHA。

#### Scenario: 有效 LINE callback

- **WHEN** LINE 回呼包含有效 state 並成功取得 provider identity
- **THEN** 系統依 member identity 規則登入既有會員或建立可登入的 LINE 會員

#### Scenario: 無效或重放 callback

- **WHEN** state 缺少、過期、未知或已使用
- **THEN** callback 被拒絕
- **AND** 不建立 Session、會員或 provider binding

#### Scenario: LINE 載入登入頁

- **WHEN** 會員選擇 LINE Login
- **THEN** 前端不向 Google reCAPTCHA 索取或提交 token

### Requirement: reCAPTCHA v3 可由模組設定控制

系統 SHALL 將 reCAPTCHA v3 套用於 Email 註冊與登入，並且只有在授權、功能開關與必要金鑰皆有效時才載入與驗證；授權前或功能關閉時 SHALL 完全略過。

#### Scenario: 未授權模組

- **WHEN** reCAPTCHA 模組未獲授權
- **THEN** 註冊與登入頁不載入 reCAPTCHA
- **AND** 後端不要求或驗證 token
- **AND** 商家不可只靠一般系統設定開啟

#### Scenario: 功能開關關閉

- **WHEN** 模組已授權但指定 action 的功能開關為關閉
- **THEN** 該 action 不載入或驗證 reCAPTCHA

#### Scenario: 分數低於門檻

- **WHEN** token 有效但指定 action 的分數低於設定門檻
- **THEN** 註冊或登入被拒絕
- **AND** 系統記錄 action、分數、結果與時間，但不記錄 token 或密碼

#### Scenario: 必須驗證時 token 缺失或無效

- **WHEN** 該 action 已授權及啟用，但 token 缺失或 provider 判定無效
- **THEN** 註冊或登入被拒絕
- **AND** 回應不顯示 provider 細節

#### Scenario: Google 驗證逾時或服務不可用

- **WHEN** reCAPTCHA 驗證逾時或 provider 無法回應
- **THEN** 本次請求暫時放行
- **AND** 系統產生可供監控識別的告警
- **AND** 不將 Secret Key 或 token 寫入日誌
