<!-- How the goals went in a year: a block for each one colored by its result, then the list. -->
<script lang="ts">
	import type { Goal } from './api.ts';
	import { goalYear, OUTCOME_LABEL, tally } from './goals.ts';

	let { goals, year, onedit }: { goals: Goal[]; year: number; onedit: (g: Goal) => void } = $props();

	const list = $derived(goalYear(goals, year));

	const ordinals = new Intl.PluralRules('en', { type: 'ordinal' });
	const SUFFIX: Record<string, string> = { one: 'st', two: 'nd', few: 'rd' };

	const nth = (n: number) => `${n}${SUFFIX[ordinals.select(n)] ?? 'th'}`;
</script>

<section aria-label="Goals">
	<div class="sec sub"><span>Goals</span></div>
	{#if list.length}
		<div class="goal-year">
			<div class="year-top">
				<span>All goals</span>
				<span class="muted small">{tally(list)}</span>
			</div>
			<div class="year-strip" aria-hidden="true">
				{#each list as g (g.goal.id)}<span class={g.outcome}></span>{/each}
			</div>
			<div class="grid">
				{#each list as { goal, outcome, streak } (goal.id)}
					<button type="button" class="goal" aria-haspopup="dialog" onclick={() => onedit(goal)}>
						<span class="goal-top">
							<span class="goal-name">
								{goal.name}
								{#if streak > 1}<span class="goal-note">{nth(streak)} year in a row</span>{/if}
							</span>
							<span class="goal-meta"><span class="outcome {outcome}">{OUTCOME_LABEL[outcome]}</span></span>
						</span>
					</button>
				{/each}
			</div>
		</div>
	{:else}
		<div class="empty-list">No goal results for {year}.</div>
	{/if}
</section>
