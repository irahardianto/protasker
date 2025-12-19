import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as api from '../api/tag.api'
import type { Tag } from '../api/tag.api'

export const useTagStore = defineStore('tag', () => {
    const tags = ref<Tag[]>([])
    
    async function fetchTags() {
        try {
            const res = await api.listTags()
            tags.value = res.tags
        } catch (e) {
            console.error('Failed to fetch tags', e)
        }
    }

    async function addTag(name: string, color: string = '#06b6d4') {
        try {
            const newTag = await api.createTag(name, color)
            tags.value.push(newTag)
            return newTag
        } catch (e) {
            console.error('Failed to create tag', e)
            throw e
        }
    }

    return { tags, fetchTags, addTag }
})
