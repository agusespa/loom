import { motion } from './motion.ts';

/**
 * Opens a sheet with the focus on its title, or on its autofocus field if it has one. By default
 * the browser would focus the first button, and draw an outline around it.
 */
export function openSheet(dialog: HTMLDialogElement) {
	dialog.showModal();
	if (dialog.querySelector('[autofocus]')) return;
	dialog.querySelector<HTMLElement>('h2[tabindex]')?.focus({ preventScroll: true });
}

/** How far (px) a sheet has to be dragged down before letting go closes it. */
const THRESHOLD = 90;
/** A quick flick closes it from this far (px)... */
const FLICK = 30;
/** ...when it's faster than this (px/ms). */
const FLICK_SPEED = 0.4;
/** Finger travel (px) ignored before deciding between a drag and a scroll. */
const SLOP = 8;

/**
 * Closes a sheet when you tap outside it or swipe it down, but not while it has a form open: a
 * stray tap would lose what was typed.
 */
export function dismissible(dialog: HTMLDialogElement) {
	const busy = () => !!dialog.querySelector('form');

	const outside = (e: MouseEvent) => {
		const r = dialog.getBoundingClientRect();
		return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
	};
	// The press has to start outside too, so selecting text past the edge doesn't close it.
	let pressed = false;
	const down = (e: PointerEvent) => (pressed = !busy() && outside(e));
	const click = (e: MouseEvent) => {
		// Taps on the backdrop land on the dialog itself.
		if (pressed && e.target === dialog && outside(e)) dialog.close();
	};

	let startY: number | null = null;
	let startX = 0;
	let dragging = false;
	let y = 0;
	let lastT = 0;
	let speed = 0;
	let closing = false;

	const slide = (to: string, ms: number) => {
		dialog.style.transition = ms ? `transform ${ms}ms ease-out` : 'none';
		dialog.style.transform = to;
	};
	const reset = () => {
		if (closing) return;
		if (dragging) slide('', motion(200));
		startY = null;
		dragging = false;
	};

	const start = (e: TouchEvent) => {
		if (closing) return;
		if (e.touches.length !== 1) return reset();
		// Scrolled down, a downward drag scrolls back up instead; on a grip, it reorders the list.
		const free = dialog.scrollTop <= 0 && !busy() && !(e.target as Element).closest('.grip');
		startY = free ? e.touches[0].clientY : null;
		startX = e.touches[0].clientX;
		lastT = e.timeStamp;
		y = speed = 0;
	};
	const move = (e: TouchEvent) => {
		if (startY === null) return;
		const t = e.touches[0];
		const dy = t.clientY - startY;
		if (!dragging) {
			const dx = Math.abs(t.clientX - startX);
			if (Math.max(dx, Math.abs(dy)) < SLOP) return;
			// Up or mostly sideways: not a swipe down.
			if (dy < dx) return void (startY = null);
			dragging = true;
		}
		// Keeps the sheet from scrolling under the drag.
		e.preventDefault();
		const to = Math.max(0, dy);
		// Floored at a frame: events closer together than that would make any nudge a flick.
		speed = (to - y) / Math.max(e.timeStamp - lastT, 16);
		y = to;
		lastT = e.timeStamp;
		slide(`translateY(${y}px)`, 0);
	};
	const end = () => {
		if (!dragging || (y < THRESHOLD && !(y >= FLICK && speed >= FLICK_SPEED))) return reset();
		startY = null;
		dragging = false;
		closing = true;
		const ms = motion(160);
		slide('translateY(100vh)', ms);
		setTimeout(() => {
			dialog.close();
			dialog.style.transition = dialog.style.transform = '';
			closing = false;
		}, ms);
	};

	dialog.addEventListener('pointerdown', down);
	dialog.addEventListener('click', click);
	dialog.addEventListener('touchstart', start, { passive: true });
	dialog.addEventListener('touchmove', move, { passive: false });
	dialog.addEventListener('touchend', end);
	dialog.addEventListener('touchcancel', reset);
	return () => {
		dialog.removeEventListener('pointerdown', down);
		dialog.removeEventListener('click', click);
		dialog.removeEventListener('touchstart', start);
		dialog.removeEventListener('touchmove', move);
		dialog.removeEventListener('touchend', end);
		dialog.removeEventListener('touchcancel', reset);
	};
}
