<!-- One sphere: how it was going at the last check-in, the visions for it and what you do for it, each edited in place. Rating it is the check-in's job. -->
<script lang="ts">
	import AddButton from './AddButton.svelte';
	import ActivityEditor, { type ActivityTarget } from './ActivityEditor.svelte';
	import type { Activity, Sphere } from './api.ts';
	import { fmt } from './dates.ts';
	import Pencil from './Pencil.svelte';
	import { AMOUNTS, FOCUS, latest, look, ofEarlier, ofMonth, SCALE } from './spheres.ts';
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
	let editing = $state.raw<ActivityTarget | null>(null);

	const sphere = $derived(spheres.find((s) => s.key === target));
	const now = $derived(sphere && latest(sphere));
	const before = $derived(sphere && now && ofEarlier(sphere.check_ins, now.date));
	const month = (date: string) => fmt(date, { month: 'long' });

	$effect(() => {
		if (!dialog) return;
		if (target && !dialog.open) {
			dialog.showModal();
			dialog.scrollTop = 0;
		} else if (!target && dialog.open) {
			dialog.close();
		}
	});

	/** How much of it was done lately, in a few words. */
	function done(a: Activity): string {
		if (a.habit) return `${a.days} of 30 days`;
		const last = a.answers.at(-1);
		const amount = last && AMOUNTS.find(([v]) => v === last.amount)?.[1];
		return last && amount ? `${amount} in ${month(last.date)}` : 'Not logged yet';
	}
</script>

<dialog
	class="sheet detail"
	bind:this={dialog}
	aria-labelledby="sphere-title"
	onclose={() => (target = null)}
>
	{#if sphere}
		{@const { color, icon } = look(sphere.key)}
		<header class="sheet-head">
			<div class="who">
				<span class="badge" style:background={color}>
					<svg viewBox="0 0 24 24" aria-hidden="true"><path d={icon} /></svg>
				</span>
				<div>
					<h2 id="sphere-title">{sphere.name}</h2>
					<p class="about">{sphere.about}</p>
				</div>
			</div>
			<button type="button" onclick={() => (target = null)}>Done</button>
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

		<div class="section-head">
			<h3 class="sheet-sub">What you do for it</h3>
			<AddButton
				label="Add activity"
				popup
				onclick={() => (editing = { sphere: sphere.key, activity: null })}
			/>
		</div>
		{#if !sphere.activities.length}<p class="about">Nothing listed yet.</p>{/if}
		<ul class="activities">
			{#each sphere.activities as a (a.id)}
				<li>
					<button
						type="button"
						aria-label="Edit {a.name}"
						aria-haspopup="dialog"
						onclick={() => (editing = { sphere: sphere.key, activity: a })}
					>
						<span class="name">{a.name}</span>
						<span class="about">{done(a)}</span>
						<Pencil />
					</button>
				</li>
			{/each}
		</ul>
	{/if}
</dialog>

<ActivityEditor bind:target={editing} {onchange} />

<style>
	.section-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin: 28px 0 12px;
	}

	.section-head .sheet-sub {
		margin: 0;
		font-size: 18px;
		color: var(--text);
	}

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

	.activities {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.activities li + li {
		border-top: 0.5px solid var(--border);
	}

	.activities button {
		display: flex;
		align-items: center;
		gap: 10px;
		width: 100%;
		min-height: 46px;
		padding: 8px 12px 8px 0;
		border: 0;
		border-radius: 0;
		text-align: left;
	}

	.activities .name {
		flex: 1;
		min-width: 0;
		font-size: 15px;
		overflow-wrap: anywhere;
	}

	.activities :global(svg) {
		flex: none;
		width: 16px;
		height: 16px;
		color: var(--faint);
	}
</style>
