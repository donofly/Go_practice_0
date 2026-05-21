import { useState, useEffect } from 'react'
import { 
  useLoginMutation, 
  useGetMeQuery, 
  useGetStrategiesQuery, 
  useCreateStrategyMutation, 
  useUpdateStrategyMutation, 
  useDeleteStrategyMutation 
} from './features/strategy/strategyApi'

export default function App() {
  // 1. 認證與狀態管理狀態
  const [token, setToken] = useState<string | null>(localStorage.getItem('token'))
  const [email, setEmail] = useState<string>('')
  const [password, setPassword] = useState<string>('')
  const [authError, setAuthError] = useState<string>('')

  // 2. 策略列表的篩選、分頁、排序狀態（完全對齊天鏡 §4.3 規範）
  const [page, setPage] = useState(1)
  const [keyword, setKeyword] = useState('')
  const [statusFilter, setStatusFilter] = useState('')
  const [sortBy, setSortBy] = useState('-created_at')

  // 3. 彈出視窗（Modal）表單狀態
  const [isDialogOpen, setIsDialogOpen] = useState(false)
  const [editingId, setEditingId] = useState<number | null>(null)
  const [formName, setFormName] = useState('')
  const [formSymbol, setFormSymbol] = useState('')
  const [formStatus, setFormStatus] = useState('inactive')
  const [formDesc, setFormDesc] = useState('')

  // 4. 宣告 RTK Query 運作 Hooks
  const [login, { isLoading: isLoggingIn }] = useLoginMutation()
  
  // 💡 只有當 token 存在時，才真正發送 /auth/me 請求
  const { data: meData, error: meError, refetch: refetchMe } = useGetMeQuery(undefined, { skip: !token })
  
  // 💡 自動連動：只要 page, keyword, statusFilter, sortBy 任何一個改變，RTK Query 會自動重新向後端拉取最新資料！
  const { data: strategyData, isLoading: isTableLoading } = useGetStrategiesQuery({
    page,
    page_size: 10,
    keyword,
    status: statusFilter,
    sort: sortBy
  }, { skip: !token })

  // 5. 處理 Token 變化
  useEffect(() => {
    if (token) {
      refetchMe()
    }
  }, [token])

  // 如果後端回傳 401 說 Token 過期了，自動登出
  useEffect(() => {
    if (meError) {
      handleLogout()
    }
  }, [meError])

  // 6. 登入商業邏輯
  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault()
    setAuthError('')
    try {
      const result = await login({ email, password }).unwrap()
      if (result?.data?.token) {
        localStorage.setItem('token', result.data.token)
        setToken(result.data.token)
        setPassword('')
      }
    } catch (err: any) {
      setAuthError(err?.data?.error?.message || '登入失敗，請檢查帳密')
    }
  }

  const handleLogout = () => {
    localStorage.removeItem('token')
    setToken(null)
    setEmail('')
  }

  // 7. 策略新增與修改提交
  const [createStrategy] = useCreateStrategyMutation()
  const [updateStrategy] = useUpdateStrategyMutation()
  const [deleteStrategy] = useDeleteStrategyMutation()

  const openCreateDialog = () => {
    setEditingId(null)
    setFormName('')
    setFormSymbol('')
    setFormStatus('inactive')
    setFormDesc('')
    setIsDialogOpen(true)
  }

  const openEditDialog = (strategy: any) => {
    setEditingId(strategy.id)
    setFormName(strategy.name)
    setFormSymbol(strategy.symbol)
    setFormStatus(strategy.status)
    setFormDesc(strategy.description || '')
    setIsDialogOpen(true)
  }

  const handleFormSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!formName || !formSymbol) return alert('名稱與標的一律不可為空')

    const payload = { name: formName, symbol: formSymbol, status: formStatus, description: formDesc }

    try {
      if (editingId) {
        await updateStrategy({ id: editingId, ...payload }).unwrap()
      } else {
        await createStrategy(payload).unwrap()
      }
      setIsDialogOpen(false)
    } catch (err) {
      alert('操作失敗，請檢查欄位規範')
    }
  }

  const handleDelete = async (id: number) => {
    if (confirm('確定要軟刪除這筆交易策略嗎？')) {
      try {
        await deleteStrategy(id).unwrap()
      } catch (err) {
        alert('刪除失敗')
      }
    }
  }

  // ==========================================
  // 🎨 畫面渲染分支 1：登入頁面 (Login Page)
  // ==========================================
  if (!token) {
    return (
      <div style={{ display: 'flex', minHeight: '100vh', alignItems: 'center', justifyContent: 'center', backgroundColor: '#f1f5f9', fontFamily: 'sans-serif' }}>
        <div style={{ width: '100%', maxWidth: '400px', padding: '2rem', backgroundColor: '#ffffff', borderRadius: '8px', boxShadow: '0 4px 6px -1px rgba(0,0,0,0.1)' }}>
          <h2 style={{ textAlign: 'center', fontSize: '1.5rem', fontWeight: 'bold', color: '#1e293b', marginBottom: '1.5rem' }}>Stranity 策略管理系統</h2>
          <form onSubmit={handleLogin}>
            <div style={{ marginBottom: '1rem' }}>
              <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: '500', color: '#475569', marginBottom: '0.25rem' }}>電子郵件</label>
              <input type="email" required value={email} onChange={e => setEmail(e.target.value)} style={{ width: '100%', padding: '0.5rem 0.75rem', border: '1px solid #cbd5e1', borderRadius: '4px', boxSizing: 'border-box' }} placeholder="trader@stranity.com" />
            </div>
            <div style={{ marginBottom: '1.5rem' }}>
              <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: '500', color: '#475569', marginBottom: '0.25rem' }}>密碼</label>
              <input type="password" required value={password} onChange={e => setPassword(e.target.value)} style={{ width: '100%', padding: '0.5rem 0.75rem', border: '1px solid #cbd5e1', borderRadius: '4px', boxSizing: 'border-box' }} />
            </div>
            {authError && <div style={{ color: '#ef4444', fontSize: '0.875rem', marginBottom: '1rem' }}>{authError}</div>}
            <button type="submit" disabled={isLoggingIn} style={{ width: '100%', padding: '0.75rem', backgroundColor: '#2563eb', color: '#ffffff', border: 'none', borderRadius: '4px', fontWeight: '600', cursor: isLoggingIn ? 'not-allowed' : 'pointer', opacity: isLoggingIn ? 0.7 : 1 }}>
              {isLoggingIn ? '正在驗證身分...' : '登入系統'}
            </button>
          </form>
        </div>
      </div>
    )
  }

  // ==========================================
  // 🎨 畫面渲染分支 2：策略後台主面板 (Dashboard)
  // ==========================================
  return (
    <div style={{ minHeight: '100vh', backgroundColor: '#f8fafc', fontFamily: 'sans-serif', margin: 0, padding: 0 }}>
      {/* 頂部導覽列 Layout Header */}
      <header style={{ backgroundColor: '#0f172a', color: '#ffffff', padding: '1rem 2rem', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
      <span style={{ fontSize: '1.25rem', fontWeight: 'bold', letterSpacing: '0.025em' }}>⚡ Stranity Quant Station</span>        <div style={{ display: 'flex', alignItems: 'center', gap: '1rem' }}>
          <span style={{ fontSize: '0.875rem', color: '#94a3b8' }}>👤 {meData?.data?.email || '連線中...'}</span>
          <button onClick={handleLogout} style={{ padding: '0.4rem 0.8rem', backgroundColor: '#334155', border: 'none', borderRadius: '4px', color: '#f8fafc', cursor: 'pointer', fontSize: '0.875rem' }}>安全登出</button>
        </div>
      </header>

      {/* 主工作區空間 */}
      <main style={{ padding: '2rem' }}>
        {/* 上方工具列：搜尋、篩選與控制項 */}
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1.5rem', gap: '1rem', flexWrap: 'wrap' }}>
          <div style={{ display: 'flex', gap: '0.75rem', alignItems: 'center' }}>
            <input type="text" placeholder="模糊搜尋策略或標的 (如 AAPL)..." value={keyword} onChange={e => { setKeyword(e.target.value); setPage(1); }} style={{ padding: '0.5rem 1rem', border: '1px solid #cbd5e1', borderRadius: '6px', width: '260px' }} />
            
            <select value={statusFilter} onChange={e => { setStatusFilter(e.target.value); setPage(1); }} style={{ padding: '0.5rem', border: '1px solid #cbd5e1', borderRadius: '6px', backgroundColor: '#fff' }}>
              <option value="">全部狀態</option>
              <option value="active">🟢 Active</option>
              <option value="inactive">🔴 Inactive</option>
            </select>

            <select value={sortBy} onChange={e => setSortBy(e.target.value)} style={{ padding: '0.5rem', border: '1px solid #cbd5e1', borderRadius: '6px', backgroundColor: '#fff' }}>
              <option value="-created_at">時間由新到舊</option>
              <option value="created_at">時間由舊到新</option>
              <option value="name">依名稱排序</option>
            </select>
          </div>

          <button onClick={openCreateDialog} style={{ padding: '0.6rem 1.2rem', backgroundColor: '#16a34a', color: '#fff', border: 'none', borderRadius: '6px', fontWeight: '600', cursor: 'pointer' }}>
            ➕ 新增策略部署
          </button>
        </div>

        {/* 中間：核心策略表格資料展示 */}
        <div style={{ backgroundColor: '#fff', borderRadius: '8px', boxShadow: '0 1px 3px rgba(0,0,0,0.05)', overflow: 'hidden', border: '1px solid #e2e8f0' }}>
          <table style={{ width: '100%', borderCollapse: 'collapse', textAlign: 'left' }}>
            <thead>
              <tr style={{ backgroundColor: '#f1f5f9', color: '#475569', fontSize: '0.875rem', borderBottom: '1px solid #e2e8f0' }}>
                <th style={{ padding: '1rem' }}>ID</th>
                <th style={{ padding: '1rem' }}>策略名稱</th>
                <th style={{ padding: '1rem' }}>商品標的 (Symbol)</th>
                <th style={{ padding: '1rem' }}>運作狀態</th>
                <th style={{ padding: '1rem' }}>描述備註</th>
                <th style={{ padding: '1rem', textAlign: 'right' }}>操作面板</th>
              </tr>
            </thead>
            <tbody>
              {isTableLoading ? (
                <tr><td colSpan={6} style={{ padding: '2rem', textAlign: 'center', color: '#64748b' }}>正在從 PostgreSQL 即時加載量化數據...</td></tr>
              ) : !strategyData?.data || strategyData.data.length === 0 ? (
                <tr><td colSpan={6} style={{ padding: '3rem', textAlign: 'center', color: '#94a3b8' }}>📭 目前無符合條件的策略部署，請點擊右上方按鈕新增。</td></tr>
              ) : (
                strategyData.data.map((strat: any) => (
                  <tr key={strat.id} style={{ borderBottom: '1px solid #f1f5f9', color: '#334155', fontSize: '0.925rem' }}>
                    <td style={{ padding: '1rem', fontWeight: '500' }}>{strat.id}</td>
                    <td style={{ padding: '1rem', color: '#0f172a', fontWeight: '500' }}>{strat.name}</td>
                    <td style={{ padding: '1rem' }}><span style={{ backgroundColor: '#e0f2fe', color: '#0369a1', padding: '0.2rem 0.5rem', borderRadius: '4px', fontWeight: 'bold', fontSize: '0.8rem' }}>{strat.symbol}</span></td>
                    <td style={{ padding: '1rem' }}>
                      <span style={{ color: strat.status === 'active' ? '#16a34a' : '#94a3b8', fontWeight: '600' }}>
                        {strat.status === 'active' ? '🟢 Active' : '🔴 Inactive'}
                      </span>
                    </td>
                    <td style={{ padding: '1rem', color: '#64748b', fontSize: '0.875rem', maxWidth: '300px', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{strat.description || '-'}</td>
                    <td style={{ padding: '1rem', gap: '0.5rem', display: 'flex' }}>
                      <button onClick={() => openEditDialog(strat)} style={{ padding: '0.3rem 0.6rem', backgroundColor: '#f1f5f9', border: '1px solid #cbd5e1', borderRadius: '4px', cursor: 'pointer', fontSize: '0.8rem' }}>編輯</button>
                      <button onClick={() => handleDelete(strat.id)} style={{ padding: '0.3rem 0.6rem', backgroundColor: '#fee2e2', color: '#ef4444', border: '1px solid #fca5a5', borderRadius: '4px', cursor: 'pointer', fontSize: '0.8rem' }}>刪除</button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        {/* 下方：分頁控制元件 shape對齊 */}
        {strategyData?.pagination && (
          <div style={{ display: 'flex', justifyContent: 'flex-end', alignItems: 'center', marginTop: '1.25rem', gap: '0.5rem' }}>
            <span style={{ fontSize: '0.875rem', color: '#64748b', marginRight: '1rem' }}>
              共 {strategyData.pagination.total} 筆資料 | 頁次 {page}
            </span>
            <button disabled={page <= 1} onClick={() => setPage(prev => prev - 1)} style={{ padding: '0.4rem 0.8rem', borderRadius: '4px', border: '1px solid #cbd5e1', backgroundColor: '#fff', cursor: page <= 1 ? 'not-allowed' : 'pointer', opacity: page <= 1 ? 0.5 : 1 }}>上一頁</button>
            <button disabled={!strategyData.data || strategyData.data.length < 10} onClick={() => setPage(prev => prev + 1)} style={{ padding: '0.4rem 0.8rem', borderRadius: '4px', border: '1px solid #cbd5e1', backgroundColor: '#fff', cursor: (!strategyData.data || strategyData.data.length < 10) ? 'not-allowed' : 'pointer', opacity: (!strategyData.data || strategyData.data.length < 10) ? 0.5 : 1 }}>下一頁</button>
          </div>
        )}
      </main>

      {/* ==========================================
          🧱 表單對話方塊彈窗 (Dialog Widget)
         ========================================== */}
      {isDialogOpen && (
        <div style={{ position: 'fixed', top: 0, left: 0, right: 0, bottom: 0, backgroundColor: 'rgba(15,23,42,0.5)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 1000 }}>
          <div style={{ backgroundColor: '#fff', padding: '2rem', borderRadius: '8px', width: '100%', maxWidth: '500px', boxShadow: '0 20px 25px -5px rgba(0,0,0,0.1)' }}>
            <h3 style={{ margin: '0 0 1.5rem 0', fontSize: '1.25rem', fontWeight: 'bold' }}>
              {editingId ? '🔧 編輯量化策略配置' : '🚀 新增量化策略部署'}
            </h3>
            <form onSubmit={handleFormSubmit}>
              <div style={{ marginBottom: '1rem' }}>
                <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: '500', marginBottom: '0.25rem' }}>策略名稱 *</label>
                <input type="text" required value={formName} onChange={e => setFormName(e.target.value)} style={{ width: '100%', padding: '0.5rem', border: '1px solid #cbd5e1', borderRadius: '4px', boxSizing: 'border-box' }} placeholder="例如: 均線黃金交叉波段" />
              </div>
              <div style={{ marginBottom: '1rem' }}>
                <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: '500', marginBottom: '0.25rem' }}>商品標的 (Symbol) *</label>
                <input type="text" required value={formSymbol} onChange={e => setFormSymbol(e.target.value)} style={{ width: '100%', padding: '0.5rem', border: '1px solid #cbd5e1', borderRadius: '4px', boxSizing: 'border-box' }} placeholder="例如: 2330, AAPL, BTCUSDT" />
              </div>
              <div style={{ marginBottom: '1rem' }}>
                <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: '500', marginBottom: '0.25rem' }}>運行狀態</label>
                <select value={formStatus} onChange={e => setFormStatus(e.target.value)} style={{ width: '100%', padding: '0.5rem', border: '1px solid #cbd5e1', borderRadius: '4px', backgroundColor: '#fff' }}>
                  <option value="inactive">🔴 暫停運作 (Inactive)</option>
                  <option value="active">🟢 線上接單 (Active)</option>
                </select>
              </div>
              <div style={{ marginBottom: '1.5rem' }}>
                <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: '500', marginBottom: '0.25rem' }}>策略描述細節</label>
                <textarea value={formDesc} onChange={e => setFormDesc(e.target.value)} style={{ width: '100%', padding: '0.5rem', border: '1px solid #cbd5e1', borderRadius: '4px', boxSizing: 'border-box', minHeight: '80px' }} placeholder="（選填）描述此策略的風控或進出場邏輯..." />
              </div>
              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '0.75rem' }}>
                <button type="button" onClick={() => setIsDialogOpen(false)} style={{ padding: '0.5rem 1rem', backgroundColor: '#f1f5f9', border: '1px solid #cbd5e1', borderRadius: '4px', cursor: 'pointer' }}>取消</button>
                <button type="submit" style={{ padding: '0.5rem 1rem', backgroundColor: '#2563eb', color: '#fff', border: 'none', borderRadius: '4px', fontWeight: '600', cursor: 'pointer' }}>儲存配置</button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  )
}