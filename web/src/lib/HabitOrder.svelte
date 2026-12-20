<script lang="ts">
	import { onDestroy, type Snippet } from 'svelte';
	import type { Habit } from './api.ts';

	let {
		habits,
		saving,
		move,
		children
	}: {
		habits: Habit[];
		saving: boolean;
		move: (from: number, to: number) => Promise<boolean>;
		children: Snippet<[Habit]>;
	} = $props();

	let list: HTMLUListElement;
	let drag = $state<{ from: number; to: number; offset: number; height: number } | null>(null);
	let choosing = $state<string | null>(null);
	let announcement = $state('');
	let cancel = () => {};
	let moved = false;
	onDestroy(() => cancel());

	async function place(from: number, to: number) {
		choosing = null;
		if (from === to || to < 0 || to >= habits.length || saving) return;
		const name = habits[from].name;
		if (await move(from, to)) announcement = name + ', position ' + (to + 1) + ' of ' + habits.length;
	}

	function keydown(event: KeyboardEvent, i: number) {
		if (event.key !== 'ArrowUp' && event.key !== 'ArrowDown') return;
		event.preventDefault();
		if (!drag) place(i, i + (event.key === 'ArrowUp' ? -1 : 1));
	}

	// Keep the captured handle in the DOM until drop. Move the other rows
	// visually, so a cancelled drag never changes the saved order.
	function start(event: PointerEvent, from: number) {
		if (saving || drag || !event.isPrimary || event.button !== 0) return;
		const handle = event.currentTarget as HTMLButtonElement;
		const sheet = list.closest('dialog')!;
		const rows = Array.from(list.children, (row) => row.getBoundingClientRect());
		const row = rows[from];
		const startScroll = sheet.scrollTop;
		const top = sheet.querySelector('header')!.getBoundingClientRect().bottom;
		const bottom = sheet.getBoundingClientRect().bottom;
		let y = event.clientY;
		let frame = 0;
		moved = false;
		handle.setPointerCapture(event.pointerId);

		function update() {
			const delta = y - event.clientY + sheet.scrollTop - startScroll;
			const offset = Math.max(
				rows[0].top - row.top,
				Math.min(delta, rows[rows.length - 1].bottom - row.bottom)
			);
			let to = from;
			while (to > 0 && row.top + offset < rows[to - 1].top + rows[to - 1].height / 2) to--;
			while (to < rows.length - 1 && row.bottom + offset > rows[to + 1].top + rows[to + 1].height / 2) to++;
			drag = { from, to, offset, height: row.height };
		}

		function scroll() {
			frame = 0;
			const speed =
				Math.min(10, Math.max(0, y - bottom + 42) / 4) - Math.min(10, Math.max(0, top + 42 - y) / 4);
			if (!speed) return;
			const before = sheet.scrollTop;
			sheet.scrollTop += speed;
			if (sheet.scrollTop === before) return;
			update();
			frame = requestAnimationFrame(scroll);
		}

		function track(e: PointerEvent) {
			if (e.pointerId !== event.pointerId) return;
			y = e.clientY;
			if (!moved && Math.abs(y - event.clientY) < 5) return;
			moved = true;
			update();
			if (!frame) frame = requestAnimationFrame(scroll);
		}
		function finish(e: PointerEvent) {
			if (e.pointerId !== event.pointerId) return;
			const to = drag?.to;
			cancel();
			if (e.type === 'pointerup' && to !== undefined) place(from, to);
		}
		function escape(e: KeyboardEvent) {
			if (e.key === 'Escape') {
				e.preventDefault();
				cancel();
			}
		}
		cancel = () => {
			cancelAnimationFrame(frame);
			drag = null;
			handle.removeEventListener('pointermove', track);
			handle.removeEventListener('pointerup', finish);
			handle.removeEventListener('pointercancel', finish);
			handle.removeEventListener('lostpointercapture', finish);
			window.removeEventListener('keydown', escape);
			sheet.removeEventListener('close', cancel);
			if (handle.hasPointerCapture(event.pointerId)) handle.releasePointerCapture(event.pointerId);
			cancel = () => {};
		};
		handle.addEventListener('pointermove', track);
		handle.addEventListener('pointerup', finish);
		handle.addEventListener('pointercancel', finish);
		handle.addEventListener('lostpointercapture', finish);
		window.addEventListener('keydown', escape);
		sheet.addEventListener('close', cancel);
	}

	function offset(i: number) {
		if (!drag) return 0;
		if (i === drag.from) return drag.offset;
		if (i > drag.from && i <= drag.to) return -drag.height;
		if (i < drag.from && i >= drag.to) return drag.height;
		return 0;
	}
</script>

<ul class="habit-list" bind:this={list} class:sorting={drag !== null}>
	{#each habits as h, i (h.key)}
		<li
			class="habit-row"
			class:lifted={drag?.from === i}
			style:translate={drag ? '0 ' + offset(i) + 'px' : undefined}
		>
			{#if habits.length > 1}
				<button
					type="button"
					class="grip"
					aria-label="Reorder {h.name}"
					aria-expanded={choosing === h.key}
					aria-keyshortcuts="ArrowUp ArrowDown"
					aria-disabled={saving}
					onpointerdown={(e) => start(e, i)}
					onkeydown={(e) => keydown(e, i)}
					onclick={(e) => {
						if (!saving && (!moved || !e.detail)) choosing = choosing === h.key ? null : h.key;
					}}
				>
					<svg width="20" height="22" viewBox="0 0 20 22" fill="currentColor" aria-hidden="true">
						{#each [5, 11, 17] as y}<circle cx="7" cy={y} r="1.6" /><circle cx="13" cy={y} r="1.6" />{/each}
					</svg>
				</button>
			{/if}
			{@render children(h)}
			{#if choosing === h.key}
				<select
					aria-label="Position of {h.name}"
					disabled={saving}
					value={i}
					onchange={(e) => place(i, Number(e.currentTarget.value))}
				>
					{#each habits as _, j}<option value={j}>{j + 1}</option>{/each}
				</select>
			{/if}
		</li>
	{/each}
</ul>
<span class="announcement" aria-live="polite">{announcement}</span>

<style>
	.grip {
		display: grid;
		place-items: center;
		flex: 0 0 44px;
		height: 44px;
		margin-left: -12px;
		touch-action: none;
		user-select: none;
		-webkit-touch-callout: none;
	}
	button.grip {
		padding: 0;
		border: 0;
		background: none;
		cursor: grab;
		color: var(--muted);
	}
	.sorting {
		user-select: none;
	}
	.sorting li:not(.lifted) {
		transition: translate 150ms ease;
	}
	.lifted {
		position: relative;
		z-index: 1;
		background: var(--surface);
		border-radius: 12px;
		box-shadow:
			0 5px 22px rgb(0 0 0 / 18%),
			0 0 0 1px var(--border);
	}
	.lifted .grip {
		cursor: grabbing;
		color: var(--text);
	}
	@media (prefers-reduced-motion: reduce) {
		.sorting li:not(.lifted) {
			transition: none;
		}
	}
	select {
		font: inherit;
		border: 1px solid var(--border);
		border-radius: 9px;
		background: var(--bg);
		color: var(--text);
		padding: 8px;
	}
	.announcement {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
	}
</style>
