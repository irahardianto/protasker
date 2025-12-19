import { mount } from '@vue/test-utils';
import SidebarList from './SidebarList.vue';
import { createPinia, setActivePinia } from 'pinia';
import { describe, it, expect, beforeEach } from 'vitest';
import { useListStore } from '../domain/list.store';

describe('SidebarList', () => {
    beforeEach(() => {
        setActivePinia(createPinia());
    });

  it('renders lists from store', async () => {
      const store = useListStore();
      store.lists = [
          { id: '1', title: 'Work', color: 'blue' },
          { id: '2', title: 'Personal', color: 'green' }
      ];
      
    const wrapper = mount(SidebarList);
    expect(wrapper.text()).toContain('Work');
    expect(wrapper.text()).toContain('Personal');
  });
});
