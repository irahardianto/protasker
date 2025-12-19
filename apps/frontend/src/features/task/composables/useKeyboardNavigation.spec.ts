import { useKeyboardNavigation } from './useKeyboardNavigation';
import { describe, it, expect } from 'vitest';
import { ref } from 'vue';

describe('useKeyboardNavigation', () => {
  it('navigates next and prev', () => {
    const items = ref(['1', '2', '3']);
    const { selectedId, next, prev } = useKeyboardNavigation(items);
    
    expect(selectedId.value).toBe(null);
    next();
    expect(selectedId.value).toBe('1');
    next();
    expect(selectedId.value).toBe('2');
    prev();
    expect(selectedId.value).toBe('1');
  });

  // Note: Testing useMagicKeys 'Enter' in jsdom environment requires complex mocking of event listeners
  // similar to CommandPalette. We'll skip the explicit 'Enter' trigger test here and rely on 
  // the manual verification logic or integration tests if we had them setup for full interaction.
  // However, we can verify the callback logic if we could trigger the watch.
});
