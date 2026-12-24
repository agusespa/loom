<script lang="ts">
	import type { Goal } from './api.ts';
	import { fmt, pct } from './dates.ts';
	import { isOverdue, recentChange } from './goals.ts';

	let { goals, today, onedit }: { goals: Goal[]; today: string; onedit: (g: Goal) => void } = $props();

	function dueLabel(due: string): string {
		const sameYear = due.slice(0, 4) === today.slice(0, 4);
		return fmt(due, { day: 'numeric', month: 'short', year: sameYear ? undefined : 'numeric' });
	}
</script>

<div class="grid">
	{#each goals as g (g.id)}
		{@const change = recentChange(g, today)}
		<button type="button" class="goal" aria-haspopup="dialog" onclick={() => onedit(g)}>
			<span class="goal-top">
				<span class="goal-name">
					{#if g.priority}<span class="prio {g.priority}" title="{g.priority} priority"></span>{/if}{g.name}
				</span>
				<span class="goal-meta">
					{#if change}
						<span
							class="trend"
							title="In the last 30 days"
							aria-label="{change > 0 ? 'Up' : 'Down'} {Math.abs(change)} points in 30 days"
							><span aria-hidden="true">{change > 0 ? '▲' : '▼'}</span>{Math.abs(change)}</span
						>
					{/if}
					{#if g.progress !== null}{pct(g.progress)}{/if}
					{#if g.progress !== null && g.due}&nbsp;·&nbsp;{/if}
					{#if g.due}<span class:overdue={isOverdue(g, today)}>{dueLabel(g.due)}</span>{/if}
				</span>
			</span>
			{#if g.progress !== null}
				<span class="bar"><span style:width="{Math.round(g.progress * 100)}%"></span></span>
			{/if}
		</button>
	{/each}
</div>
