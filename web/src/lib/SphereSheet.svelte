<!-- One sphere: how it was going at the last check-in and the visions for it, edited in place. Rating it is the check-in's job. -->
<script lang="ts">
	import type { Sphere } from './api.ts';
	import { fmt } from './dates.ts';
	import { dismissible, openSheet } from './sheet.ts';
	import SheetClose from './SheetClose.svelte';
	import { FOCUS, latest, look, ofEarlier, ofMonth, SCALE } from './spheres.ts';
	import VisionList from './VisionList.svelte';

	let {
		target = $bindable(),
		spheres,
		today,
		oncheckin,
		onchange
	}: {
		/** The key of the sphere to show; null closes the sheet. */
		target: string | null;
		spheres: Sphere[];
		today: string;
		/** Opens this month's check-in for the sphere. */
		oncheckin: (key: string) => void;
		/** Called after a saved change, so the spheres can be loaded again. */
		onchange: () => Promise<unknown>;
	} = $props();

	let dialog = $state<HTMLDialogElement>();

	const sphere = $derived(spheres.find((s) => s.key === target));
	const now = $derived(sphere && latest(sphere));
	const before = $derived(sphere && now && ofEarlier(sphere.check_ins, now.date));
	const month = (date: string) => fmt(date, { month: 'long' });

	$effect(() => {
		if (!dialog) return;
		if (target && !dialog.open) {
			openSheet(dialog);
			dialog.scrollTop = 0;
		} else if (!target && dialog.open) {
			dialog.close();
		}
	});
</script>

<dialog
	class="sheet detail"
	bind:this={dialog}
	aria-labelledby="sphere-title"
	onclose={() => (target = null)}
	{@attach dismissible}
>
	{#if sphere}
		{@const { color, icon } = look(sphere.key)}
		<header class="sheet-head">
			<div class="who">
				<span class="badge" style:background={color}>
					<svg viewBox="0 0 24 24" aria-hidden="true"><path d={icon} /></svg>
				</span>
				<div>
					<h2 id="sphere-title" tabindex="-1">{sphere.name}</h2>
					<p class="about">{sphere.about}</p>
				</div>
			</div>
			<SheetClose onclick={() => (target = null)} />
		</header>

		<section class="status" aria-label="Last check-in">
			{#if now}
				<div class="rating">
					<b style:color>{now.score}</b>
					<div>
						<p>{SCALE[now.score - 1]}</p>
						<p class="about">
							{FOCUS.find(([f]) => f === now.focus)?.[1]}
							{now.focus === 'right' ? 'on focus' : 'focus'} · {month(now.date)}{#if before}
								· {month(before.date)}: {before.score}{/if}
						</p>
					</div>
				</div>
				{#if now.improve}<p class="improve"><span>To improve it</span>{now.improve}</p>{/if}
			{:else}
				<p class="about">Not rated yet.</p>
			{/if}
			<button
				type="button"
				class:primary={!ofMonth(sphere.check_ins, today)}
				aria-haspopup="dialog"
				onclick={() => oncheckin(sphere.key)}
				>{ofMonth(sphere.check_ins, today)
					? `Change ${month(today)} check-in`
					: `Check in for ${month(today)}`}</button
			>
		</section>

		{#key sphere.key}<VisionList {sphere} {color} {onchange} />{/key}
	{/if}
</dialog>

<style>
	.who {
		display: flex;
		align-items: center;
		gap: 12px;
		min-width: 0;
	}

	.badge {
		flex: none;
		display: grid;
		place-items: center;
		width: 40px;
		height: 40px;
		border-radius: 50%;
	}

	.badge svg {
		width: 22px;
		height: 22px;
		fill: none;
		stroke: #fff;
		stroke-width: 1.8;
		stroke-linecap: round;
		stroke-linejoin: round;
	}

	.about {
		margin: 0;
		font-size: 13px;
		color: var(--muted);
	}

	.status {
		display: flex;
		flex-direction: column;
		gap: 12px;
		margin-top: 16px;
		padding: 14px;
		border-radius: 14px;
		background: var(--tint);
	}

	.status button {
		min-height: 44px;
		font-weight: 600;
	}

	.rating {
		display: flex;
		align-items: center;
		gap: 14px;
	}

	.rating b {
		min-width: 24px;
		font-size: 38px;
		line-height: 1;
		text-align: center;
		font-variant-numeric: tabular-nums;
	}

	.rating p:first-child {
		margin: 0;
		font-weight: 600;
	}

	.improve {
		margin: 0;
		font-size: 15px;
		overflow-wrap: anywhere;
	}

	.improve span {
		display: block;
		font-size: 12px;
		color: var(--muted);
	}
</style>
