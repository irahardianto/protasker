import { mount } from '@vue/test-utils';
import TaskList from './TaskList.vue';
import { createPinia, setActivePinia } from 'pinia';
import { describe, it, expect, beforeEach } from 'vitest';

describe('TaskList', () => {
    beforeEach(() => {
        setActivePinia(createPinia());
    });

  it('uses draggable component', () => {
    const wrapper = mount(TaskList, {
        global: {
            stubs: {
                draggable: true 
            }
        }
    });
    
    expect(wrapper.find('draggable-stub').exists()).toBe(true);
  });
});
