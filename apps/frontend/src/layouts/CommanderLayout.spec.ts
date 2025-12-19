import { mount } from '@vue/test-utils';
import CommanderLayout from './CommanderLayout.vue';
import { describe, it, expect } from 'vitest';

describe('CommanderLayout', () => {
  it('renders three distinct areas', () => {
    const wrapper = mount(CommanderLayout, {
      slots: {
        sidebar: '<div id="sidebar-content">Sidebar</div>',
        default: '<div id="main-content">Main</div>',
        details: '<div id="details-content">Details</div>'
      }
    });
    
    expect(wrapper.find('#sidebar-content').exists()).toBe(true);
    expect(wrapper.find('#main-content').exists()).toBe(true);
    expect(wrapper.find('#details-content').exists()).toBe(true);
  });
});
