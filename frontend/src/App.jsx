import { useState } from 'react'
import Balance from './components/Balance'
import CreateOrder from './components/CreateOrder'
import OrderList from './components/OrderList'
import './index.css'

function App() {
  const [userID, setUserID] = useState(1)

  return (
    <div>
      <h1>GoZon Orders</h1>

      <div className="card">
        <label>Current User ID: </label>
        <input
          type="number"
          value={userID}
          onChange={(e) => setUserID(Number(e.target.value))}
          style={{ width: '100px', display: 'inline-block' }}
        />
      </div>

      <div className="grid">
        <div style={{ display: 'flex', flexDirection: 'column', gap: '2rem' }}>
          <Balance userID={userID} />
          <CreateOrder userID={userID} onOrderCreated={() => { }} />
          {/* No need to explicit trigger */}
        </div>

        <div>
          <OrderList userID={userID} />
        </div>
      </div>
    </div>
  )
}

export default App
