import { ref, type Ref, watch } from 'vue';
import { useMagicKeys } from '@vueuse/core';

export function useKeyboardNavigation(itemIds: Ref<string[]>, onSelect?: (id: string) => void) {
  const selectedId = ref<string | null>(null);
  const { j, k, enter } = useMagicKeys();

  watch(j, (v) => {
    if (v) next();
  });

  watch(k, (v) => {
    if (v) prev();
  });

  watch(enter, (v) => {
    if (v && selectedId.value && onSelect) {
      onSelect(selectedId.value);
    }
  });

  function next() {
    if (!itemIds.value.length) return;
    if (!selectedId.value) {
      selectedId.value = itemIds.value[0];
      return;
    }
    const idx = itemIds.value.indexOf(selectedId.value);
    if (idx < itemIds.value.length - 1) {
      selectedId.value = itemIds.value[idx + 1];
    }
  }

  function prev() {
    if (!itemIds.value.length) return;
    if (!selectedId.value) {
      selectedId.value = itemIds.value[itemIds.value.length - 1];
      return;
    }
    const idx = itemIds.value.indexOf(selectedId.value);
    if (idx > 0) {
      selectedId.value = itemIds.value[idx - 1];
    }
  }

  return { selectedId, next, prev };
}
