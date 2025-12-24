import { useState } from 'react'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'

function CreateOrder({ userID, onOrderCreated }) {
    const [item, setItem] = useState('Super Pad')
    const [amount, setAmount] = useState(5000)

    const handleSubmit = async (e) => {
        e.preventDefault()
        try {
            const res = await fetch(`${API_URL}/orders`, {
                method: 'POST',
                body: JSON.stringify({
                    user_id: userID,
                    item: item,
                    amount: Number(amount)
                })
            })
            if (res.ok) {
                onOrderCreated()
                // Trigger refresh?
            } else {
                alert('Failed to create order')
            }
        } catch (err) {
            console.error(err)
            alert('Error creating order')
        }
    }

    return (
        <div className="card">
            <h2>New Order</h2>
            <form onSubmit={handleSubmit}>
                <div className="input-group">
                    <label>Item Name</label>
                    <input value={item} onChange={e => setItem(e.target.value)} />
                </div>
                <div className="input-group">
                    <label>Cost (cents)</label>
                    <input type="number" value={amount} onChange={e => setAmount(e.target.value)} />
                </div>
                <button type="submit">Buy Now</button>
            </form>
        </div>
    )
}

export default CreateOrder
