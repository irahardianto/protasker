import type { List } from '../domain/list.store'

const BASE_URL = 'http://localhost:4000'
const getToken = () => localStorage.getItem('token') || 'dummy-token'

export async function createList(title: string): Promise<List> {
    const res = await fetch(`${BASE_URL}/lists`, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${getToken()}`
        },
        body: JSON.stringify({ title })
    })
    if (!res.ok) throw new Error('Failed to create list')
    return res.json()
}

export async function listLists(): Promise<{ lists: List[] }> {
    const res = await fetch(`${BASE_URL}/lists`, {
        headers: {
            'Authorization': `Bearer ${getToken()}`
        }
    })
    if (!res.ok) throw new Error('Failed to fetch lists')
    return res.json()
}
