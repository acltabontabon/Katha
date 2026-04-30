/** Prefer the native picker when supported; always falls back to focus. */
export function openNativeDatePicker(input: HTMLInputElement | null): void {
  if (!input) return;
  const picker = (input as HTMLInputElement & { showPicker?: () => void }).showPicker;
  if (typeof picker === "function") {
    try {
      picker.call(input);
      return;
    } catch {
      /* user agent may reject showPicker outside a gesture */
    }
  }
  input.focus();
}
