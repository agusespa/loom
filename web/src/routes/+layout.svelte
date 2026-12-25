<script lang="ts">
	import '../app.css';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { fly } from 'svelte/transition';
	import { installErrorToasts } from '#lib/errors.ts';
	import { motion } from '#lib/motion.ts';
	import { runToastAction, toast } from '#lib/toast.svelte.ts';

	let { children } = $props();

	const TABS = [
		{ href: '/', label: 'Habits', icon: 'M4 12.5l5 5L20 6.5' },
		{
			href: '/goals',
			label: 'Goals',
			icon: 'M21 12a9 9 0 1 1-18 0a9 9 0 0 1 18 0M16.5 12a4.5 4.5 0 1 1-9 0a4.5 4.5 0 0 1 9 0M12 12h.01'
		},
		{
			href: '/spheres',
			label: 'Spheres',
			// From Tabler Icons, as in spheres.ts.
			icon: 'M9 12a3 3 0 1 0 6 0a3 3 0 1 0-6 0M12 2a3 3 0 0 1 3 3c0 .562-.259 1.442-.776 2.64l-.724 1.36l1.76-1.893c.499-.6.922-1 1.27-1.205a2.968 2.968 0 0 1 4.07 1.099a3.011 3.011 0 0 1-1.09 4.098c-.374.217-.99.396-1.846.535l-2.664.366l2.4.326c1 .145 1.698.337 2.11.576a3.011 3.011 0 0 1 1.09 4.098a2.968 2.968 0 0 1-4.07 1.098c-.348-.202-.771-.604-1.27-1.205l-1.76-1.893l.724 1.36c.516 1.199.776 2.079.776 2.64a3 3 0 0 1-6 0c0-.562.259-1.442.776-2.64l.724-1.36l-1.76 1.893c-.499.601-.922 1-1.27 1.205a2.968 2.968 0 0 1-4.07-1.098a3.011 3.011 0 0 1 1.09-4.098c.374-.218.99-.396 1.846-.536l2.664-.366l-2.4-.325c-1-.145-1.698-.337-2.11-.576a3.011 3.011 0 0 1-1.09-4.099a2.968 2.968 0 0 1 4.07-1.099c.348.203.771.604 1.27 1.205l1.76 1.894c-1-2.292-1.5-3.625-1.5-4a3 3 0 0 1 3-3z'
		},
		{
			href: '/profile',
			label: 'Profile',
			icon: 'M16 8a4 4 0 1 1-8 0a4 4 0 0 1 8 0M4.5 20.5a7.5 7.5 0 0 1 15 0'
		}
	];

	const tab = $derived(TABS.findIndex((t) => t.href === page.url.pathname));

	onMount(installErrorToasts);
</script>

{@render children()}

<!-- Screens opened from a tab, like Settings, have a back button instead, as in Gympass. -->
{#if tab >= 0}
	<nav class="tabs" aria-label="Sections" style:--tab={tab} style:--tabs={TABS.length}>
		<span class="indicator" aria-hidden="true"></span>
		{#each TABS as t, i (t.href)}
			<a href={t.href} aria-current={i === tab ? 'page' : undefined}>
				<svg viewBox="2 2 20 20" aria-hidden="true"><path d={t.icon} /></svg>
				<span>{t.label}</span>
			</a>
		{/each}
	</nav>
{/if}

<!-- One short message at a time, as in Gympass: uncaught errors land here instead of failing silently. -->
{#if toast.current}
	{@const t = toast.current}
	<div
		class="toast"
		role="status"
		in:fly={{ y: 24, duration: motion(220) }}
		out:fly={{ y: 12, duration: motion(160) }}
	>
		<span>{t.message}</span>
		{#if t.action}
			<button onclick={runToastAction}>{t.action.label}</button>
		{/if}
	</div>
{/if}

<style>
	/* Floating pill tab bar, centered above the home indicator, as in Gympass. */
	.tabs {
		position: fixed;
		left: 50%;
		bottom: calc(env(safe-area-inset-bottom) + 2px);
		transform: translateX(-50%);
		z-index: 18;
		display: flex;
		width: min(calc(100% - 48px), 300px);
		/* Gap between the bar's edge and the active tab's pill. */
		--inset: 3px;
		padding: var(--inset);
		border-radius: 999px;
		background: var(--glass);
		-webkit-backdrop-filter: var(--glass-filter);
		backdrop-filter: var(--glass-filter);
		box-shadow: var(--glass-edge), var(--glass-shadow);
	}

	.tabs a {
		flex: 1;
		display: flex;
		flex-direction: column;
		align-items: center;
		position: relative;
		z-index: 1;
		gap: 4px;
		padding: 7px 0 8px;
		border-radius: 999px;
		color: var(--text);
		font-size: 13px;
		font-weight: 500;
		line-height: 1;
		text-decoration: none;
		transition:
			color 0.3s,
			transform 0.15s;
		-webkit-user-select: none;
		user-select: none;
	}

	.tabs a:active {
		transform: scale(0.94);
	}

	.tabs a[aria-current] {
		color: var(--tab-current);
	}

	/*
	 * viewBox is cropped to the drawing. At 22px the tallest icon, the flower, is as tall as Gympass's
	 * tallest; the margin makes up its 24px icon row, so both bars are the same height.
	 */
	.tabs svg {
		width: 22px;
		height: 22px;
		margin: 1px 0;
		overflow: visible; /* the flower's petals reach the edge */
		fill: none;
		stroke: currentColor;
		stroke-width: 1.7;
		stroke-linecap: round;
		stroke-linejoin: round;
	}

	/* The active tab's background, sliding under whichever tab is selected. */
	.indicator {
		position: absolute;
		top: var(--inset);
		bottom: var(--inset);
		left: var(--inset);
		width: calc((100% - 2 * var(--inset)) / var(--tabs));
		border-radius: 999px;
		background: var(--tab-pill);
		transform: translateX(calc(var(--tab) * 100%));
		transition: transform 0.38s cubic-bezier(0.3, 1.3, 0.5, 1);
	}

	@media (prefers-reduced-motion: reduce) {
		.indicator {
			transition: none;
		}
	}

	.toast {
		position: fixed;
		left: 50%;
		bottom: calc(env(safe-area-inset-bottom) + var(--tabs-h) + 20px);
		transform: translateX(-50%);
		z-index: 20;
		display: flex;
		align-items: center;
		gap: 0.75rem;
		width: min(calc(100% - 32px), 400px);
		min-height: 44px;
		padding: 0.4rem 0.4rem 0.4rem 1rem;
		border-radius: 14px;
		background: var(--glass);
		-webkit-backdrop-filter: var(--glass-filter);
		backdrop-filter: var(--glass-filter);
		box-shadow: var(--glass-edge), var(--glass-shadow);
		font-size: 0.95rem;
	}

	.toast span {
		flex: 1;
	}

	.toast button {
		border: 0;
		background: transparent;
		color: var(--accent);
		font: inherit;
		font-weight: 600;
		padding: 0.5rem 0.75rem;
		cursor: pointer;
	}
</style>
