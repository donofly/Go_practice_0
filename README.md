# Sandra_go_practice_project

本專案為一個Full-stack 策略管理控制面板，專為量化交易員設計，用於管理個人專屬的交易策略。系統採用前後端分離架構，並完全透過 Docker 進行容器化一鍵部署。

##  技術總覽

- **後端**: Go 1.26 / Gin Web Framework / GORM (Object Relational Mapping)
- **前端**: React 18 / Vite / TypeScript (嚴格模式) / Tailwind CSS v4 / Redux Toolkit & RTK Query
- **資料庫**: PostgreSQL 15
- **運維部署**: Docker / Docker Compose

##  如何啟動

請確保本地已安裝 **Docker** 與 **Docker Desktop**，並於專案總目錄下執行：

```powershell

git clone https://github.com/donofly/Go_practice_0.git

docker compose up --build

# seed 測試資料
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/register" -Method Post -ContentType "application/json" -Body '{"email":"demo@example.com","password":"demo1234"}'
# 登入帳號：demo@example.com
# 登入密碼：demo1234

進入 http://localhost:5173
```

## 專案結構
參考04_pre_onboarding_project.md中的結構
```text
LIL_PROJ/
├── backend/                  #  後端 Go 專案
│   ├── cmd/server/main.go    # 總入口（負責環境變數讀取）
│   └── internal/
│       ├── model/            # 資料定義層（GORM 結構體設計、Soft Delete）
│       ├── pkg/              # 公共基礎套件（Bcrypt 密碼鎖、統一 Response 信封）
│       ├── api/middleware/   # 保全中間件（JWT 認證、防範越權）
│       └── repository/ & service/ & api/ 
├── frontend/                 #  前端 React 
│   └── src/
│       ├── features/         
│       ├── store/            
│       └── App.tsx           
└── docker-compose.yml      
```

## 已知限制
* **Refresh Token 未實作**：目前僅實作單一 JWT Token 簽發（效期 1 小時），Token 過期後前端會引發 401 錯誤並直接彈回登入頁，未實作會直接刷新的機制。

* **密碼複雜度強校驗未引進**：目前在 Handler 層僅透過 Gin Binding 限制密碼長度介於 6~30 碼，尚未實作 Regex 強制要求大寫字母、數字與特殊符號之組合。

* **高並發資料寫入鎖定未實作**：策略狀態變更未加入資料庫鎖機制，若有多個外部訊號源同時在超短時間更新同一筆策略狀態，可能產生競爭。
## 我會怎麼改進(若有更多時間)
* 解決上述沒做好的部分

## 參考資料
* https://gobyexample.com/ (golang的官方字典)
* 網路上的資料
* Gemini的鼎力相助
