# Accessibility Statement

Katha aims to be usable with a keyboard and assistive technology while staying local-first and privacy-preserving.

## Current status

Katha has **not** been through a formal accessibility audit yet, and it does **not** currently claim conformance with WCAG 2.2 A, AA, or AAA.

This document describes the accessibility support that exists today, the gaps we already know about, and how to report problems so they can be fixed.

## What Katha supports today

Based on the current app implementation, Katha already includes these accessibility foundations:

- Native interactive elements such as `button`, `input`, and labeled form controls are used throughout the setup, reading, and archive flows.
- Important async and error states are announced with `role="status"`, `role="alert"`, and `aria-live` regions.
- Modal surfaces such as archive deletion flows and the custom date picker expose dialog semantics with `role="dialog"` and `aria-modal="true"`.
- Interactive controls that need extra context include accessible names such as `aria-label`, `aria-labelledby`, `aria-expanded`, and `aria-pressed`.
- Decorative icons are hidden from assistive technology with `aria-hidden` where appropriate.
- Focus-visible styles are present on major interactive controls so keyboard users can track their current position.

## Keyboard access

Katha is intended to work with standard keyboard navigation:

- `Tab` and `Shift+Tab` move through interactive controls.
- `Enter` and `Space` activate native buttons and button-like controls.
- `Escape` closes some transient UI, including the chapter-range menu and the custom date-range picker.
- Archive management, settings actions, and chapter generation controls are exposed as keyboard-focusable elements rather than pointer-only affordances.

Katha does **not** currently document or ship app-wide keyboard shortcuts beyond the standard behavior above.

## Screen reader support

Current support includes:

- Live announcements for loading and status changes in generation flows.
- Accessible labels for key controls such as settings, focus mode, calendar navigation, and date-range selection.
- Dialog titles and modal labels for destructive confirmation flows.
- Listbox and option semantics for the chapter-range chooser.

## Known gaps

The following gaps are known or not yet fully verified:

- No formal accessibility audit or manual screen-reader certification has been completed yet.
- No automated accessibility test suite runs in CI today.
- Overlay focus management has not yet been comprehensively verified across all dialogs, drawers, and popovers.
- No dedicated accessibility preferences are available yet, such as reduced motion controls, contrast settings, or text-size controls inside the app.
- The custom calendar and some rich reading UI still need broader testing with VoiceOver and keyboard-only navigation.
- There is no dedicated keyboard-shortcuts reference because Katha does not currently provide custom global shortcuts.

## Reporting accessibility issues

If you hit an accessibility problem, please open a GitHub issue and include:

- What you were trying to do
- What happened instead
- Your OS version
- Whether you were using keyboard-only navigation, VoiceOver, or another assistive tool
- Screenshots or a short screen recording, if available

Issue tracker: <https://github.com/acltabontabon/Katha/issues>

## Planned direction

Near-term accessibility work should focus on:

- Manual keyboard and VoiceOver passes across setup, reading, archive, and settings flows
- Improving focus trapping and focus restoration in overlays
- Adding automated accessibility checks where feasible
- Publishing a stronger conformance target after an audit
