const BASE_URL = 'http://localhost:4000'

const getToken = () => localStorage.getItem('token') || 'dummy-token'

export interface Tag {
    id: string
    name: string
    color: string
}

export async function listTags(): Promise<{tags: Tag[]}> {
    const res = await fetch(`${BASE_URL}/tags`, {
      headers: {
        'Authorization': `Bearer ${getToken()}`
      }
    })
    if (!res.ok) throw new Error('Failed to list tags')
    return await res.json()
}

export async function createTag(name: string, color: string): Promise<Tag> {
    const res = await fetch(`${BASE_URL}/tags`, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${getToken()}`
        },
        body: JSON.stringify({ name, color })
    })
    if (!res.ok) throw new Error('Failed to create tag')
    return await res.json()
}
