<script lang="ts">
	import { onMount } from 'svelte';
	import { fetchSpheres, type Spheres } from '#lib/api.ts';
	import { fmt } from '#lib/dates.ts';
	import PullToRefresh from '#lib/PullToRefresh.svelte';
	import SphereCheckIn from '#lib/SphereCheckIn.svelte';
	import SphereSheet from '#lib/SphereSheet.svelte';
	import SphereWheel from '#lib/SphereWheel.svelte';
	import { advice, due, FOCUS, lastCheckIn, latest, level, look } from '#lib/spheres.ts';

	let data = $state.raw<Spheres | null>(null);
	let banner = $state<'offline' | 'expired' | { status: number } | null>(null);
	let target = $state.raw<string[] | null>(null); // the keys of the spheres being rated
	let shown = $state<string | null>(null); // the key of the sphere being looked at
	let loads = 0; // only the newest load is applied

	// Tabler icons, like the ones in spheres.ts.
	const DOWN = 'M3 12a9 9 0 1 0 18 0a9 9 0 1 0-18 0M8 12l4 4l4-4M12 8v8';
	const UP = 'M3 12a9 9 0 1 0 18 0a9 9 0 1 0-18 0M8 12l4-4l4 4M12 8v8';
	const BULB =
		'M3 12h1m8-9v1m8 8h1m-15.4-6.4l.7.7m12.1-.7l-.7.7M9 16a5 5 0 1 1 6 0a3.5 3.5 0 0 0-1 3a2 2 0 0 1-4 0a3.5 3.5 0 0 0-1-3M9.7 17h4.6';

	const left = $derived(data ? due(data) : []);
	const tip = $derived(data && advice(data.spheres));
	const status = $derived.by(() => {
		if (!data) return '';
		const last = lastCheckIn(data.spheres);
		return last ? `Last check-in ${fmt(last, { day: 'numeric', month: 'long' })}` : 'No check-ins yet';
	});

	// The spheres as last loaded, shown at launch while load() asks the server for the latest.
	const SAVED = 'loom:spheres-v2'; // the first version had no activities
	function restore() {
		try {
			data = JSON.parse(localStorage.getItem(SAVED) ?? 'null');
		} catch {
			localStorage.removeItem(SAVED);
		}
	}

	async function load() {
		const n = ++loads;
		const res = await fetchSpheres();
		if (n !== loads) return;
		if (res.kind === 'ok') {
			data = { spheres: res.spheres, today: res.today };
			localStorage.setItem(SAVED, JSON.stringify(data));
			banner = null;
		} else {
			banner = res.kind === 'error' ? { status: res.status } : res.kind;
		}
	}

	onMount(() => {
		restore();
		load();
		const onVisible = () => document.visibilityState === 'visible' && load();
		document.addEventListener('visibilitychange', onVisible);
		return () => document.removeEventListener('visibilitychange', onVisible);
	});
</script>

<PullToRefresh onrefresh={load} />
{#if data}
	<SphereSheet
		bind:target={shown}
		spheres={data.spheres}
		today={data.today}
		oncheckin={(key) => (target = [key])}
		onchange={load}
	/>
	<SphereCheckIn bind:target spheres={data.spheres} today={data.today} onchange={load} />
{/if}

<main>
	<div class="band band-top slim">
		<header class="top">
			<h1>Spheres</h1>
			<span class="band-status muted">{status}</span>
		</header>
	</div>

	{#if banner}
		<div class="banner" role="status">
			{#if banner === 'offline'}
				Couldn't reach Loom. Check your connection.
			{:else if banner === 'expired'}
				Your session expired. <a href="/?signin">Sign in again</a>
			{:else}
				Couldn't load your spheres (HTTP {banner.status}).
			{/if}
		</div>
	{/if}

	{#if data}
		{#if left.length}
			<button
				type="button"
				class="review-card"
				aria-haspopup="dialog"
				onclick={() => (target = left.map((s) => s.key))}
			>
				<span>
					<b>{fmt(data.today, { month: 'long' })} check-in</b>
					<span class="muted small"
						>{left.length === data.spheres.length
							? `Rate your ${left.length} spheres`
							: `${left.length} ${left.length === 1 ? 'sphere' : 'spheres'} left`}</span
					>
				</span>
				<svg class="chev" viewBox="0 0 9 14" aria-hidden="true"><path d="M1.5 1.5 7 7l-5.5 5.5" /></svg>
			</button>
		{/if}

		<div class="flower">
			<SphereWheel spheres={data.spheres} onpick={(s) => (shown = s.key)} />
		</div>

		{#if tip}
			<section class="tip" aria-label="Where to focus">
				<h2>{tip.title}</h2>
				{#each tip.notes as note (note)}<p>{note}</p>{/each}
			</section>
		{/if}

		<div class="spheres">
			{#each data.spheres as s (s.key)}
				{@const c = latest(s)}
				{@const { color, icon } = look(s.key)}
				<button type="button" class="sphere" aria-haspopup="dialog" onclick={() => (shown = s.key)}>
					<svg viewBox="0 0 24 24" aria-hidden="true" style:color><path d={icon} /></svg>
					<span class="text">
						<span class="name">{s.name}</span>
						{#if c && c.focus !== 'right'}
							<span class="note">
								<svg viewBox="0 0 24 24" aria-hidden="true"
									><path d={c.focus === 'too_little' ? DOWN : UP} /></svg
								>
								<span>{FOCUS.find(([f]) => f === c.focus)?.[1]} focus</span>
							</span>
						{/if}
						{#if c?.improve}
							<span class="note">
								<svg viewBox="0 0 24 24" aria-hidden="true"><path d={BULB} /></svg>
								<span><span class="hidden">To improve it:</span> {c.improve}</span>
							</span>
						{/if}
					</span>
					<b class="score {c ? level(c.score) : ''}">{c?.score ?? '–'}</b>
				</button>
			{/each}
		</div>
	{/if}
</main>

<style>
	.flower {
		margin: 22px 0 18px;
	}

	.tip {
		margin-bottom: 20px;
	}

	.tip h2 {
		margin: 0 0 4px;
		font-size: 21px;
		line-height: 1.25;
		letter-spacing: -0.01em;
	}

	.tip p {
		margin: 0;
		color: var(--muted);
		overflow-wrap: anywhere;
	}

	.spheres {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	.sphere {
		display: flex;
		align-items: center;
		gap: 12px;
		width: 100%;
		min-height: 64px;
		padding: 11px 12px 11px 14px;
		border: 0.5px solid var(--border);
		border-radius: var(--radius);
		background: var(--surface);
		color: inherit;
		font: inherit;
		text-align: left;
		cursor: pointer;
	}

	.sphere svg {
		flex: none;
		width: 22px;
		height: 22px;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.8;
		stroke-linecap: round;
		stroke-linejoin: round;
	}

	.text {
		flex: 1;
		min-width: 0;
	}

	.name {
		display: block;
		font-weight: 500;
	}

	.note {
		display: flex;
		gap: 6px;
		margin-top: 3px;
		font-size: 13px;
		line-height: 18px;
		color: var(--muted);
	}

	.note > span {
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.note svg {
		width: 16px;
		height: 16px;
		margin-top: 1px; /* centers it on the first line */
	}

	/* The bulb says it to the eye; this says it to a screen reader. */
	.hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}

	.score {
		--level: var(--muted);
		flex: none;
		display: grid;
		place-items: center;
		width: 42px;
		height: 42px;
		border-radius: 12px;
		background: color-mix(in srgb, var(--level) 16%, transparent);
		color: color-mix(in srgb, var(--level) 65%, var(--text)); /* toward the text color, to stay readable */
		font-size: 20px;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
	}

	.score.low {
		--level: var(--missed);
	}

	.score.middle {
		--level: var(--planned);
	}

	.score.high {
		--level: var(--done);
	}
</style>
