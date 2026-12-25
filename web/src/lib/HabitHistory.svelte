<!--
	A year of habits, a column a week: adherence over all of them on top, then a line for each one that
	opens on tap to the days it was done, in its thread color. Every chart shares the same columns, so weeks line up down the card.
-->
<script lang="ts">
	import type { History } from './api.ts';
	import { addDays, dayDiff, fmt, pct } from './dates.ts';

	let { history }: { history: History } = $props();

	const PITCH = 6; // a day's square and the gap after it
	const SIZE = 5;
	const BARS = 36;

	const width = $derived(history.weeks * PITCH - (PITCH - SIZE));
	const height = 7 * PITCH - (PITCH - SIZE);

	/** Each month's initial over its first week: the first one with its Thursday in that month. */
	const months = $derived.by(() => {
		const out: { x: number; label: string }[] = [];
		let last = '';
		for (let w = 0; w < history.weeks; w++) {
			const month = fmt(addDays(history.start, w * 7 + 3), { month: 'short' });
			if (month !== last) out.push({ x: w * PITCH, label: month[0] });
			last = month;
		}
		return out;
	});

	/** One path for many squares, so a year of days is a handful of elements. */
	function squares(days: number[]): string {
		return days
			.map((d) => `M${Math.floor(d / 7) * PITCH} ${(d % 7) * PITCH}h${SIZE}v${SIZE}h-${SIZE}z`)
			.join('');
	}

	const all = $derived(Array.from({ length: history.weeks * 7 }, (_, i) => i));
	const slot = (date: string) => dayDiff(history.start, date);
	/** The days a habit could have been done: from its start up to today. */
	function counted(since: string): number[] {
		const from = slot(since);
		const to = slot(history.today);
		return all.filter((d) => d >= from && d <= to);
	}

	const days = (n: number) => `${n} ${n === 1 ? 'day' : 'days'}`;
</script>

<div class="history-card">
	<div class="habit-year">
		<div class="line">
			<span class="habit">All habits</span>
			<span class="muted small">Adherence <b>{pct(history.adherence)}</b></span>
		</div>
		<svg
			class="chart"
			viewBox="0 0 {width} {BARS + 12}"
			role="img"
			aria-label="Adherence by week in {history.year}: {pct(history.adherence)} overall"
		>
			<path class="base" d="M0 {BARS + 0.25}H{width}" />
			{#each history.trend as a, w (w)}
				{#if a !== null}
					{@const h = Math.max(a * BARS, 1)}
					<rect class="week" x={w * PITCH} y={BARS - h} width={SIZE} height={h} rx="1" />
				{/if}
			{/each}
			{#each months as m (m.x)}
				<text x={m.x} y={BARS + 10}>{m.label}</text>
			{/each}
		</svg>
	</div>

	{#each history.habits as h, i (h.key)}
		<details class="habit-year" style:--hc={h.archived ? 'var(--muted)' : `var(--thread-${i % 5})`}>
			<summary class="line">
				<span class="habit">{h.name}</span>
				<span class="muted small"
					>{days(h.days.length)} · {#if h.archived}Archived{:else}<b>{pct(h.adherence)}</b>{/if}</span
				>
				<svg class="chev" viewBox="0 0 9 14" aria-hidden="true"><path d="M1.5 1.5 7 7l-5.5 5.5" /></svg>
			</summary>
			<svg
				class="chart"
				viewBox="0 0 {width} {height}"
				role="img"
				aria-label="{h.name} in {history.year}: done on {days(h.days.length)}{h.archived
					? ', archived'
					: `, ${pct(h.adherence)} adherence`}"
			>
				<path class="off" d={squares(all)} />
				<path class="on" d={squares(counted(h.since))} />
				<path class="done" d={squares(h.days.map(slot))} />
			</svg>
		</details>
	{/each}
</div>

<style>
	.history-card {
		padding: 0 12px;
		background: var(--surface);
		border: 0.5px solid var(--border);
		border-radius: var(--radius);
	}
	.habit-year {
		padding: 12px 0;
	}
	details.habit-year {
		padding: 0;
	}
	details[open] {
		padding-bottom: 12px;
	}
	.habit-year + .habit-year {
		border-top: 0.5px solid var(--border);
	}
	.line {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 12px;
		margin-bottom: 8px;
		font-variant-numeric: tabular-nums;
	}
	summary.line {
		margin: 0;
		padding: 12px 0;
		cursor: pointer;
	}
	summary::-webkit-details-marker {
		display: none; /* the chevron stands in for it */
	}
	details[open] .line {
		padding-bottom: 8px;
	}
	.line .small {
		flex: none;
		margin-left: auto;
	}
	.line .chev {
		flex: none;
		align-self: center;
		color: var(--faint);
		transition: transform 0.16s ease-out;
	}
	details[open] .chev {
		transform: rotate(90deg);
	}
	.line b {
		color: var(--text);
		font-weight: 600;
	}
	.habit {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--hc, inherit);
		font-weight: 500;
	}
	.chart {
		display: block;
		width: 100%;
	}
	.base {
		stroke: var(--border);
		stroke-width: 0.5;
	}
	.week {
		fill: var(--text);
	}
	text {
		fill: var(--muted);
		font-size: 8px;
	}
	.off {
		fill: var(--tint);
		opacity: 0.6;
	}
	.on {
		fill: color-mix(in srgb, var(--hc) 16%, var(--tint));
	}
	.done {
		fill: var(--hc);
	}
</style>
