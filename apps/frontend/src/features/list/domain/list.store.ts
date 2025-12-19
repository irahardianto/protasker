import { defineStore } from 'pinia';
import { ref } from 'vue';
import { listLists, createList } from '../api/list.api';

export interface List {
    id: string;
    title: string;
    color: string;
}

export const useListStore = defineStore('list', () => {
    const lists = ref<List[]>([]);
    const selectedListId = ref<string | null>(null);
    
    const fetchLists = async () => {
        try {
            const res = await listLists();
            lists.value = res.lists;
        } catch (e) {
            console.error(e);
        }
    };
    
    const addList = async (title: string) => {
        try {
            const newList = await createList(title);
            lists.value.push(newList);
        } catch (e) {
            console.error(e);
        }
    };

    const selectList = (id: string | null) => {
        selectedListId.value = id;
    };

    return { lists, selectedListId, fetchLists, addList, selectList };
});
