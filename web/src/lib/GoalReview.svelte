<!-- The year-end review: each open goal in turn gets its result for the year, then carries on or closes. -->
<script lang="ts">
	import { failureText, updateGoal, type Goal, type Outcome } from './api.ts';
	import { fmt, pct } from './dates.ts';
	import { openSheet } from './sheet.ts';
	import { OUTCOME_LABEL, OUTCOMES, withResult } from './goals.ts';

	let {
		open = $bindable(),
		review,
		today,
		onchange
	}: {
		open: boolean;
		/** What's left to review; null when nothing is. */
		review: { year: number; goals: Goal[] } | null;
		today: string;
		/** Called after each saved answer, so the goals can be loaded again. */
		onchange: () => Promise<unknown>;
	} = $props();

	let dialog = $state<HTMLDialogElement>();
	// The goals as they were when the review opened, so that saving one doesn't move the rest.
	let queue = $state.raw<Goal[]>([]);
	let year = $state(0);
	let index = $state(0);
	let skipped = $state(0);
	let saving = $state(false);
	let error = $state<string | null>(null);
	let outcome = $state<Outcome | null>(null);
	let carryOn = $state<boolean | null>(null);
	let due = $state('');

	const goal = $derived<Goal | undefined>(queue[index]);
	const oldDue = $derived(goal?.due ?? null);
	/** A due date that has passed, or does before the next year starts, has to be set again. */
	const dueOver = $derived(!!oldDue && (oldDue < today || oldDue <= `${year}-12-31`));
	const facts = $derived.by(() => {
		if (!goal) return '';
		const parts: string[] = [];
		if (goal.progress !== null) {
			const start = goal.history.findLast((e) => e.date < `${year}-01-01`) ?? goal.history[0];
			const from = pct(start.progress);
			const to = pct(goal.progress);
			parts.push(from === to ? to : `${from} → ${to}`);
		}
		if (goal.due) parts.push(`due ${fmt(goal.due, { day: 'numeric', month: 'short', year: 'numeric' })}`);
		for (const r of goal.results.slice(-3)) parts.push(`${r.year} ${r.outcome}`);
		return parts.join(' · ');
	});

	$effect(() => {
		if (!dialog) return;
		if (open && !dialog.open && review) {
			queue = review.goals;
			year = review.year;
			skipped = 0;
			show(0);
			openSheet(dialog);
		} else if (!open && dialog.open) {
			dialog.close();
		}
	});

	function show(i: number) {
		index = i;
		const g = queue[i];
		outcome = null;
		carryOn = g?.horizon === 'perennial' ? true : null;
		due = '';
		error = null;
		if (dialog) dialog.scrollTop = 0;
	}

	function skip() {
		skipped++;
		show(index + 1);
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (!goal || !outcome || carryOn === null || saving) return;
		saving = true;
		error = null;
		const { id, horizon, name, priority } = goal;
		const res = await updateGoal(id, {
			horizon,
			name,
			priority,
			due: carryOn && dueOver ? due || null : goal.due,
			progress: null,
			results: withResult(goal.results, year, outcome),
			closed: !carryOn
		});
		if (res.kind === 'ok') {
			await onchange();
			show(index + 1);
		} else {
			error = failureText(res);
		}
		saving = false;
	}

	function close() {
		if (!saving) open = false;
	}
</script>

{#snippet choices<T>(label: string, options: [T, string][], value: T | null, set: (v: T) => void)}
	<div class="field">
		<span>{label}</span>
		<div class="days" role="group" aria-label={label}>
			{#each options as [v, text] (v)}
				<button type="button" class="day" aria-pressed={value === v} onclick={() => set(v)}>{text}</button>
			{/each}
		</div>
	</div>
{/snippet}

<dialog
	class="sheet detail"
	bind:this={dialog}
	aria-labelledby="review-title"
	oncancel={(e) => {
		e.preventDefault();
		close();
	}}
	onclose={() => (open = false)}
>
	<form class="habit-form" onsubmit={submit}>
		<header class="sheet-head">
			{#if goal}
				<button type="button" class="cancel" disabled={saving} onclick={close}>Close</button>
			{/if}
			<h2 id="review-title" tabindex="-1">Review {year}</h2>
			{#if goal}
				<button type="submit" class="primary" disabled={saving || !outcome || carryOn === null}>Next</button>
			{:else}
				<button type="button" class="primary" onclick={close}>Done</button>
			{/if}
		</header>
		{#if goal}
			<p class="hint">{index + 1} of {queue.length}</p>
			<p class="review-goal">{goal.name}</p>
			{#if facts}<p class="review-facts">{facts}</p>{/if}
			{@render choices(
				`How did it go in ${year}?`,
				OUTCOMES.map((o): [Outcome, string] => [o, OUTCOME_LABEL[o]]),
				outcome,
				(o) => (outcome = o)
			)}
			{@render choices(
				'And now?',
				[
					[true, `Continue in ${year + 1}`],
					[false, 'Let it go']
				],
				carryOn,
				(c) => (carryOn = c)
			)}
			{#if carryOn && dueOver}
				<label class="field">
					<span>New due date (optional)</span>
					<input type="date" min={today} bind:value={due} />
				</label>
			{/if}
			{#if error}<p class="sheet-error" role="alert">{error}</p>{/if}
			<div class="actions manage">
				<button type="button" disabled={saving} onclick={skip}>Skip for now</button>
			</div>
		{:else if skipped}
			<p class="review-goal">{skipped} {skipped === 1 ? 'goal still needs' : 'goals still need'} a result</p>
			<p class="review-facts">The review stays on the Goals tab until they have one.</p>
		{:else}
			<p class="review-goal">{year} is reviewed</p>
			<p class="review-facts">You'll find it in your Profile.</p>
		{/if}
	</form>
</dialog>
