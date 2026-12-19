import { useEffect, useState } from 'react'

// รูปแบบ JSON ที่ได้จาก GET /health ของ backend
type HealthResponse = {
  status: string
  database: string
  redis: string
}

// หน้า placeholder: เช็คว่า frontend -> backend -> DB/Redis ต่อกันได้ครบ
// หน้าจริง (ตารางพัสดุ, ฟอร์ม) จะทำในขั้น Frontend
function App() {
  const [health, setHealth] = useState<HealthResponse | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState<boolean>(true)

  useEffect(() => {
    // เรียกผ่าน /api เสมอ: nginx (ใน Docker) หรือ Vite (ตอน dev) จะส่งต่อให้ backend
    // เหตุผล: frontend ไม่ต้องรู้ URL ของ backend และไม่ต้องตั้ง CORS
    fetch('/api/health')
      .then(async (res) => {
        const data = (await res.json()) as HealthResponse
        setHealth(data)
        if (!res.ok) {
          setError(`Backend is not healthy (HTTP ${res.status})`)
        }
      })
      .catch((err: unknown) => {
        setError(err instanceof Error ? err.message : 'Cannot reach backend')
      })
      .finally(() => setLoading(false))
  }, [])

  return (
    <main>
      <h1>Mini Parcel &amp; Status Tracker</h1>
      <h2>System status</h2>
      {loading && <p>Checking...</p>}
      {error && <p className="error">{error}</p>}
      {health && (
        <ul>
          <li>Backend: <span className={health.status === 'ok' ? 'ok' : 'error'}>{health.status}</span></li>
          <li>Database: <span className={health.database === 'ok' ? 'ok' : 'error'}>{health.database}</span></li>
          <li>Redis: <span className={health.redis === 'ok' ? 'ok' : 'error'}>{health.redis}</span></li>
        </ul>
      )}
    </main>
  )
}

export default App
