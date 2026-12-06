import { watch, onBeforeUnmount, nextTick, Ref } from 'vue';

/**
 * Handles Escape-key dismissal and returns focus to the trigger element when a dialog closes.
 */
export function useDialogA11y(
  isOpen: Ref<boolean>,
  onClose: () => void,
  dialogRef?: Ref<HTMLElement | null>
) {
  let previousActive: HTMLElement | null = null;

  const handleKeydown = (event: KeyboardEvent) => {
    if (event.key === 'Escape' && isOpen.value) {
      event.preventDefault();
      onClose();
    }
  };

  watch(isOpen, async (open) => {
    if (open) {
      previousActive = document.activeElement instanceof HTMLElement ? document.activeElement : null;
      window.addEventListener('keydown', handleKeydown);
      await nextTick();
      const target = dialogRef?.value?.querySelector<HTMLElement>(
        'input, select, textarea, button:not([disabled]), [href], [tabindex]:not([tabindex="-1"])'
      );
      target?.focus();
    } else {
      window.removeEventListener('keydown', handleKeydown);
      if (previousActive && document.contains(previousActive)) {
        previousActive.focus();
      }
      previousActive = null;
    }
  });

  onBeforeUnmount(() => {
    window.removeEventListener('keydown', handleKeydown);
  });
}
