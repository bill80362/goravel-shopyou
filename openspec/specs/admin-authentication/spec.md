# admin-authentication Specification

## Purpose

定義 ShopYou 單一超級管理員的帳號建立、憑證驗證、後台 Session、登入失敗鎖定與主機端維護契約，確保後台能力只能由受保護的管理員身份使用。

## Requirements

### Requirement: 單一管理員帳號

系統 SHALL 僅維護一筆可用的超級管理員帳號；該帳號 MUST 使用獨立於會員的身份資料，且不得由 Seed 或公開 HTTP route 建立第二筆帳號。

#### Scenario: 首次建立管理員

- **WHEN** 主機操作者在尚無管理員時執行建立命令並提供有效帳號與密碼
- **THEN** 系統建立唯一超級管理員
- **AND** 系統只保存密碼雜湊
- **AND** 命令留下成功稽核紀錄

#### Scenario: 嘗試建立第二位管理員

- **WHEN** 系統已存在管理員且主機操作者再次執行建立命令
- **THEN** 系統拒絕建立新帳號
- **AND** 原帳號資料保持不變

#### Scenario: Seed 不建立管理員憑證

- **WHEN** 開發或測試環境執行 Seed
- **THEN** 系統不得建立預設管理員帳號或密碼

### Requirement: 管理員帳號密碼規則

系統 SHALL 要求管理員帳號為經 trim 的非空字串，密碼 MUST 至少 8 碼且同時包含英文字母與數字；帳號比對 SHALL 對大小寫做一致的正規化處理。

#### Scenario: 有效憑證建立或重設

- **WHEN** 主機操作者提交有效帳號及符合長度與字元規則的密碼
- **THEN** 系統接受憑證並保存其不可逆雜湊

#### Scenario: 密碼不符合規則

- **WHEN** 提交的密碼少於 8 碼或缺少英文字母、數字
- **THEN** 建立或重設作業被拒絕
- **AND** 既有帳號狀態不變
- **AND** 命令輸出與稽核不得包含密碼或雜湊

### Requirement: 管理員登入

系統 SHALL 僅允許使用正確帳號與密碼的管理員建立後台 Session，登入失敗 MUST 使用相同的無差別錯誤，且會員 Session 不得當作管理員 Session 使用。

#### Scenario: 正確管理員憑證登入

- **WHEN** 管理員提交正確帳號與密碼
- **THEN** 系統建立管理員 Session
- **AND** 回應導向受保護的後台狀態頁
- **AND** 系統記錄登入成功事件

#### Scenario: 錯誤帳號或密碼

- **WHEN** 帳號不存在或密碼不正確
- **THEN** 系統拒絕登入
- **AND** 回應不得透露帳號是否存在
- **AND** 系統依相同原則累計失敗

#### Scenario: 使用會員 Session 存取後台

- **WHEN** 只有會員 Session 的請求存取受保護管理員路由
- **THEN** 系統拒絕存取或導向管理員登入
- **AND** 不授予管理員身份

### Requirement: 管理員登入失敗鎖定

系統 SHALL 依「正規化帳號識別＋IP」累計失敗登入，預設連續失敗 10 次後暫時鎖定 15 分鐘；成功登入 SHALL 清除該組合的失敗狀態。

#### Scenario: 達到登入失敗上限

- **WHEN** 同一帳號識別與 IP 連續失敗 10 次
- **THEN** 後續登入在 15 分鐘內被拒絕
- **AND** 回應只提示稍後重試，不洩漏帳號存在
- **AND** 系統記錄鎖定事件

#### Scenario: 鎖定期間提交正確密碼

- **WHEN** 帳號識別與 IP 尚在鎖定期間
- **THEN** 即使密碼正確也不得登入或清除鎖定

#### Scenario: 成功登入清除失敗計數

- **WHEN** 未鎖定的管理員以正確憑證登入
- **THEN** 對應帳號識別與 IP 的失敗計數被清除

### Requirement: 管理員 Session policy

系統 SHALL 使用資料庫支援的 Session 管理管理員登入狀態；管理員 Session MUST 在最後活動後 30 分鐘過期，不提供記住我，登出或密碼變更 SHALL 撤銷相對應 Session。

#### Scenario: Session 閒置逾時

- **WHEN** 管理員 Session 超過 30 分鐘未活動
- **THEN** 後續受保護請求不再視為已登入
- **AND** 系統清除無效的 application session 狀態

#### Scenario: 管理員登入表單沒有記住我

- **WHEN** 管理員開啟或提交登入表單
- **THEN** 頁面不得提供記住我選項
- **AND** 後端不得依使用者輸入延長管理員 Session

#### Scenario: 管理員登出

- **WHEN** 管理員提交登出
- **THEN** 目前 Session 被撤銷
- **AND** 後續使用該 Session 的後台請求被拒絕

#### Scenario: 密碼重設撤銷 Session

- **WHEN** 主機操作者成功重設管理員密碼
- **THEN** 所有既有管理員 Session 立即失效

### Requirement: 後台路由保護

系統 SHALL 提供可重用的管理員 guest 與 authenticated middleware；受保護後台路由 MUST 將已驗證管理員載入 request context，未登入請求不得進入 handler。

#### Scenario: 有效管理員 Session 存取後台

- **WHEN** 有效管理員 Session 存取受保護後台路由
- **THEN** middleware 更新最後活動時間
- **AND** 管理員身份可供 handler 使用

#### Scenario: 未登入存取後台

- **WHEN** 未登入或 Session 已撤銷的請求存取受保護後台路由
- **THEN** handler 不被執行
- **AND** 系統導向登入頁或拒絕請求

#### Scenario: 已登入管理員開啟登入頁

- **WHEN** 管理員以有效 Session 開啟登入頁
- **THEN** 系統導向管理員狀態頁而不顯示 guest 登入表單

### Requirement: 主機端帳號維護

系統 SHALL 提供只能從主機／部署環境執行的命令，用於建立唯一管理員、重設密碼與解除登入鎖定；公開 Web route MUST NOT 提供對等功能。

#### Scenario: 主機端重設密碼

- **WHEN** 主機操作者成功執行管理員密碼重設命令
- **THEN** 系統更新密碼雜湊
- **AND** 撤銷所有既有管理員 Session
- **AND** 記錄操作者、結果與時間，但不記錄新密碼

#### Scenario: 主機端解除鎖定

- **WHEN** 主機操作者執行解除鎖定命令
- **THEN** 指定或現行管理員帳號的登入失敗與鎖定狀態被清除
- **AND** 下次登入可重新計算失敗次數
- **AND** 系統記錄操作結果

#### Scenario: Web 無法重設管理員密碼

- **WHEN** 使用者嘗試透過公開 HTTP route 重設管理員密碼
- **THEN** 系統不提供此端點或回應不存在

### Requirement: 管理員安全稽核與敏感資料保護

系統 SHALL 記錄管理員登入、鎖定、登出、Session 撤銷、建立與密碼重設等安全事件，稽核與一般 log MUST NOT 包含明文密碼、密碼雜湊、Session 識別資訊或 cookie 值。

#### Scenario: 記錄成功與失敗事件

- **WHEN** 管理員驗證或主機維護操作完成或被拒絕
- **THEN** 系統記錄事件類型、結果、時間及非敏感操作者資訊
- **AND** 失敗事件不得因寫入稽核而揭露帳號是否存在

#### Scenario: 檢查敏感資料輸出

- **WHEN** 測試或操作檢查 command output、HTTP response、一般 log 與 audit metadata
- **THEN** 密碼、密碼雜湊、Session 識別資訊與 cookie 值均不得出現
