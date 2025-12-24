import { useState, useEffect } from 'react'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'

function Balance({ userID }) {
    const [balance, setBalance] = useState({ balance: 0 })
    const [loading, setLoading] = useState(false)

    const fetchBalance = async () => {
        try {
            setLoading(true)
            const res = await fetch(`${API_URL}/balance?user_id=${userID}`)
            if (res.ok) {
                const data = await res.json()
                setBalance(data)
            } else {
                if (res.status === 500) {
                    // For now just 0
                }
            }
        } catch (e) {
            console.error(e)
        } finally {
            setLoading(false)
        }
    }

    const deposit = async () => {
        try {
            await fetch(`${API_URL}/deposit`, {
                method: 'POST',
                body: JSON.stringify({ user_id: userID, amount: 10000 }), // 100.00
            })
            fetchBalance()
        } catch (e) { console.error(e) }
    }

    const createAccount = async () => {
        try {
            await fetch(`${API_URL}/account`, {
                method: 'POST',
                body: JSON.stringify({ user_id: userID }),
            })
            fetchBalance()
        } catch (e) { console.error(e) }
    }

    useEffect(() => {
        fetchBalance()
        const interval = setInterval(fetchBalance, 5000)
        return () => clearInterval(interval)
    }, [userID])

    return (
        <div className="card">
            <h2>Wallet</h2>
            <div style={{ fontSize: '2em', fontWeight: 'bold' }}>
                ${(balance.balance / 100).toFixed(2)}
            </div>
            <div style={{ display: 'flex', gap: '1rem', marginTop: '1rem' }}>
                <button onClick={deposit} disabled={loading}>+ $100 Demo Deposit</button>
                <button onClick={createAccount} disabled={loading}>Init Account</button>
            </div>
        </div>
    )
}

export default Balance
