<!-- How the goals went, a card a year: a block for each goal colored by its result, and the list on tap. -->
<script lang="ts">
	import type { Goal } from './api.ts';
	import { goalHistory, OUTCOME_LABEL, tally } from './goals.ts';

	let { goals, onedit }: { goals: Goal[]; onedit: (g: Goal) => void } = $props();

	const years = $derived(goalHistory(goals));

	const ordinals = new Intl.PluralRules('en', { type: 'ordinal' });
	const SUFFIX: Record<string, string> = { one: 'st', two: 'nd', few: 'rd' };

	const nth = (n: number) => `${n}${SUFFIX[ordinals.select(n)] ?? 'th'}`;
</script>

{#if years.length}
	<section aria-label="History">
		<div class="sec"><span>History</span></div>
		{#each years as y (y.year)}
			<details class="goal-year">
				<summary>
					<span class="year-top">
						<b>{y.year}</b>
						<span class="muted small">{tally(y.goals)}</span>
						<svg class="chev" viewBox="0 0 9 14" aria-hidden="true"><path d="M1.5 1.5 7 7l-5.5 5.5" /></svg>
					</span>
					<span class="year-strip" aria-hidden="true">
						{#each y.goals as g (g.goal.id)}<span class={g.outcome}></span>{/each}
					</span>
				</summary>
				<div class="grid">
					{#each y.goals as { goal, outcome, streak } (goal.id)}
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
			</details>
		{/each}
	</section>
{/if}
