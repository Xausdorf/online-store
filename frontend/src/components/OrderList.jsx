import { useState, useEffect } from 'react'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'

function OrderList({ userID }) {
    const [orders, setOrders] = useState([])

    const fetchOrders = async () => {
        try {
            const res = await fetch(`${API_URL}/orders?user_id=${userID}`)
            if (res.ok) {
                const data = await res.json()
                setOrders(data || [])
            }
        } catch (e) {
            console.error(e)
        }
    }

    useEffect(() => {
        fetchOrders()
        const interval = setInterval(fetchOrders, 2000) // Every 2s
        return () => clearInterval(interval)
    }, [userID])

    const getStatusClass = (status) => {
        switch (status) {
            case 'NEW': return 'status-new'
            case 'FINISHED': return 'status-finished'
            case 'CANCELLED': return 'status-cancelled'
            default: return ''
        }
    }

    return (
        <div className="card">
            <h2>History</h2>
            {orders.length === 0 ? <p>No orders yet</p> : (
                <table style={{ width: '100%', borderCollapse: 'collapse' }}>
                    <thead>
                        <tr style={{ borderBottom: '1px solid #444' }}>
                            <th style={{ textAlign: 'left', padding: '0.5rem' }}>ID</th>
                            <th style={{ textAlign: 'left', padding: '0.5rem' }}>Item</th>
                            <th style={{ textAlign: 'right', padding: '0.5rem' }}>Amount</th>
                            <th style={{ textAlign: 'right', padding: '0.5rem' }}>Status</th>
                        </tr>
                    </thead>
                    <tbody>
                        {orders.map(order => (
                            <tr key={order.id} style={{ borderBottom: '1px solid #333' }}>
                                <td style={{ padding: '0.5rem' }}>#{order.id}</td>
                                <td style={{ padding: '0.5rem' }}>{order.item}</td>
                                <td style={{ padding: '0.5rem', textAlign: 'right' }}>${(order.amount / 100).toFixed(2)}</td>
                                <td style={{ padding: '0.5rem', textAlign: 'right' }} className={getStatusClass(order.status)}>
                                    {order.status}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            )}
        </div>
    )
}

export default OrderList
