<script lang="ts">
	import { onMount } from 'svelte';
	import { fetchSpheres, type Spheres } from '#lib/api.ts';
	import { fmt } from '#lib/dates.ts';
	import PullToRefresh from '#lib/PullToRefresh.svelte';
	import SphereCheckIn from '#lib/SphereCheckIn.svelte';
	import SphereWheel from '#lib/SphereWheel.svelte';
	import { advice, due, FOCUS, lastCheckIn, latest, look } from '#lib/spheres.ts';

	let data = $state.raw<Spheres | null>(null);
	let banner = $state<'offline' | 'expired' | { status: number } | null>(null);
	let target = $state.raw<string[] | null>(null); // the keys of the spheres being rated
	let loads = 0; // only the newest load is applied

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
			<SphereWheel spheres={data.spheres} onpick={(s) => (target = [s.key])} />
		</div>

		{#if tip}
			<section class="tip" aria-label="Where to focus">
				<h2>{tip.title}</h2>
				{#each tip.notes as note (note)}<p>{note}</p>{/each}
			</section>
		{/if}

		<div class="grid">
			{#each data.spheres as s (s.key)}
				{@const c = latest(s)}
				{@const { color, icon } = look(s.key)}
				<button type="button" class="goal sphere" aria-haspopup="dialog" onclick={() => (target = [s.key])}>
					<svg viewBox="0 0 24 24" aria-hidden="true" style:color><path d={icon} /></svg>
					<span class="text">
						<span class="goal-top">
							<span class="goal-name">{s.name}</span>
							<span class="goal-meta">
								{#if c && c.focus !== 'right'}
									{FOCUS.find(([f]) => f === c.focus)?.[1]} focus&nbsp;·&nbsp;
								{/if}
								<b>{c?.score ?? '–'}</b>
							</span>
						</span>
						{#if c?.improve}<span class="goal-note">{c.improve}</span>{/if}
					</span>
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

	.sphere {
		display: flex;
		align-items: center;
		gap: 12px;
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

	.text .goal-note {
		overflow-wrap: anywhere;
	}

	.goal-meta b {
		font-size: 15px;
		font-weight: 600;
		color: var(--text);
	}
</style>
