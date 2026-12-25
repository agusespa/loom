/**
 * Opens a sheet with the focus on its title, or on its autofocus field if it has one. By default
 * the browser would focus the first button, and draw an outline around it.
 */
export function openSheet(dialog: HTMLDialogElement) {
	dialog.showModal();
	if (dialog.querySelector('[autofocus]')) return;
	dialog.querySelector<HTMLElement>('h2[tabindex]')?.focus({ preventScroll: true });
}
