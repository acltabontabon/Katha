/**
 * Scrolls `el` into view when the page scroll lives on an ancestor (e.g. AppShell
 * `overflow-y-auto`) instead of the document — `element.scrollIntoView()` often
 * only nudges `window` and appears to do nothing in that layout.
 */
export function scrollIntoNestedScrollContainer(
  el: HTMLElement,
  options: { behavior?: ScrollBehavior } = {},
): void {
  const { behavior = "smooth" } = options;

  let node: HTMLElement | null = el.parentElement;
  let outermost: HTMLElement | null = null;
  while (node) {
    const { overflowY } = window.getComputedStyle(node);
    if (
      (overflowY === "auto" || overflowY === "scroll" || overflowY === "overlay") &&
      node.scrollHeight > node.clientHeight + 2
    ) {
      outermost = node;
    }
    node = node.parentElement;
  }

  if (!outermost) {
    el.scrollIntoView({ behavior, block: "start" });
    return;
  }

  const marginTop = Number.parseFloat(window.getComputedStyle(el).scrollMarginTop) || 0;
  const top =
    el.getBoundingClientRect().top -
    outermost.getBoundingClientRect().top +
    outermost.scrollTop -
    marginTop;

  outermost.scrollTo({ top: Math.max(0, top), behavior });
}
