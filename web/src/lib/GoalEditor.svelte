<script lang="ts" module>
	import type { Goal, Horizon } from './api.ts';

	/** The goal to edit, or what a new one starts as. */
	export type GoalTarget = { goal: Goal } | { goal: null; horizon: Horizon };
</script>

<script lang="ts">
	import {
		createGoal,
		deleteGoal,
		failureText,
		updateGoal,
		type GoalInput,
		type Outcome,
		type Priority,
		type SaveResult,
		type YearResult
	} from './api.ts';
	import { fmt, pct } from './dates.ts';
	import { openSheet } from './sheet.ts';
	import { closingYear, OUTCOME_LABEL, OUTCOMES, withResult } from './goals.ts';

	let {
		target = $bindable(),
		today,
		onchange
	}: {
		/** What is being edited; null closes the sheet. */
		target: GoalTarget | null;
		today: string;
		/** Called after a saved change, so the goals can be loaded again. */
		onchange: () => Promise<unknown>;
	} = $props();

	const HORIZONS: [Horizon, string][] = [
		['short_term', 'Short-term'],
		['perennial', 'Perennial']
	];
	const PRIORITIES: [Priority | null, string][] = [
		['high', 'High'],
		['mid', 'Mid'],
		['low', 'Low'],
		[null, 'None']
	];

	let dialog = $state<HTMLDialogElement>();
	let saving = $state(false);
	let error = $state<string | null>(null);
	let confirmDelete = $state(false);
	let name = $state('');
	let horizon = $state<Horizon>('short_term');
	let priority = $state<Priority | null>(null);
	let due = $state('');
	/** The result it closes with; null keeps it open. */
	let outcome = $state<Outcome | null>(null);
	let results = $state.raw<YearResult[]>([]);
	/** Whole percent; null while the goal doesn't track progress. */
	let progress = $state<number | null>(null);
	let progressChanged = $state(false);

	const goal = $derived(target?.goal ?? null);
	const thisYear = $derived(Number(today.slice(0, 4)));
	const valid = $derived(!!name.trim());
	const lastYear = $derived(goal ? closingYear(goal, today) : thisYear);
	/**
	 * The years besides the one it closes with. Reopening a goal closed for this year takes that
	 * result back, so the year's review asks for it again.
	 */
	const earlier = $derived(
		outcome || (goal?.closed_on && lastYear === thisYear) ? withResult(results, lastYear, null) : results
	);
	const history = $derived(goal ? goal.history.toReversed() : []);

	$effect(() => {
		if (!dialog) return;
		if (!target) {
			if (dialog.open) dialog.close();
			return;
		}
		const g = target.goal;
		name = g?.name ?? '';
		horizon = target.goal ? target.goal.horizon : target.horizon;
		priority = g?.priority ?? null;
		due = g?.due ?? '';
		outcome = g?.closed_on ? g.results.at(-1)!.outcome : null;
		results = g?.results ?? [];
		progress = g && g.progress !== null ? Math.round(g.progress * 100) : null;
		progressChanged = false;
		confirmDelete = false;
		error = null;
		if (!dialog.open) openSheet(dialog);
		dialog.scrollTop = 0;
	});

	/** Runs a write, reloads the goals and closes the sheet; on failure it stays open and says why. */
	async function save(write: () => Promise<SaveResult>) {
		if (saving) return;
		saving = true;
		error = null;
		const res = await write();
		if (res.kind === 'ok') {
			await onchange();
			target = null;
		} else {
			error = failureText(res);
		}
		saving = false;
	}

	function submit(e: SubmitEvent) {
		e.preventDefault();
		if (!valid) return;
		const input: GoalInput = {
			horizon,
			name: name.trim(),
			priority,
			due: horizon === 'short_term' && due ? due : null,
			progress: progressChanged && progress !== null ? progress / 100 : null,
			results: outcome ? withResult(earlier, lastYear, outcome) : earlier,
			closed: outcome !== null
		};
		const id = goal?.id;
		save(() => (id === undefined ? createGoal(input) : updateGoal(id, input)));
	}

	function close() {
		if (!saving) target = null;
	}
</script>

{#snippet choices<T>(label: string, options: [T, string][], value: T, set: (v: T) => void)}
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
	aria-labelledby="goal-title"
	oncancel={(e) => {
		e.preventDefault();
		close();
	}}
	onclose={() => (target = null)}
>
	{#if target}
		<form class="habit-form" onsubmit={submit}>
			<header class="sheet-head">
				<button type="button" class="cancel" disabled={saving} onclick={close}>Cancel</button>
				<h2 id="goal-title" tabindex="-1">{goal ? 'Edit goal' : 'Add goal'}</h2>
				<button type="submit" class="primary" disabled={saving || !valid}>{goal ? 'Save' : 'Add'}</button>
			</header>
			<label class="field">
				<span>Name</span>
				<!-- svelte-ignore a11y_autofocus -->
				<input bind:value={name} maxlength="500" required autocomplete="off" autofocus={!goal} />
			</label>
			{@render choices('Kind', HORIZONS, horizon, (h) => (horizon = h))}
			{#if horizon === 'short_term'}
				<label class="field">
					<span>Due (optional)</span>
					<input type="date" bind:value={due} />
				</label>
			{/if}
			{@render choices('Priority', PRIORITIES, priority, (p) => (priority = p))}
			<label class="field">
				<span class="progress-label"
					>Progress <b>{progress === null ? 'Not tracked' : `${progress}%`}</b></span
				>
				<input
					type="range"
					min="0"
					max="100"
					step="5"
					value={progress ?? 0}
					oninput={(e) => {
						progress = e.currentTarget.valueAsNumber;
						progressChanged = true;
					}}
				/>
			</label>
			{#if goal}
				{@render choices(
					'Result',
					[[null, 'Open'], ...OUTCOMES.map((o): [Outcome, string] => [o, OUTCOME_LABEL[o]])],
					outcome,
					(o: Outcome | null) => (outcome = o)
				)}
				{#if goal.closed_on && outcome}
					<p class="hint">
						Closed {fmt(goal.closed_on, { day: 'numeric', month: 'short', year: 'numeric' })}.
					</p>
				{:else if outcome}
					<p class="hint">
						Saving closes this goal with this result for {lastYear}. You can open it again later.
					</p>
				{/if}
				{#each earlier.toReversed() as r (r.year)}
					{@render choices(
						`Result for ${r.year}`,
						OUTCOMES.map((o): [Outcome, string] => [o, OUTCOME_LABEL[o]]),
						r.outcome,
						(o: Outcome) => (results = withResult(results, r.year, o))
					)}
				{/each}
			{/if}
			{#if history.length > 1}
				<details class="history">
					<summary>Progress history</summary>
					<ul>
						{#each history as e (e.date)}
							<li>
								<span>{fmt(e.date, { day: 'numeric', month: 'short', year: 'numeric' })}</span>
								<span>{pct(e.progress)}</span>
							</li>
						{/each}
					</ul>
				</details>
			{/if}

			{#if error}<p class="sheet-error" role="alert">{error}</p>{/if}
			{#if goal && !confirmDelete}
				<div class="actions manage">
					<button type="button" class="danger" disabled={saving} onclick={() => (confirmDelete = true)}
						>Delete</button
					>
				</div>
			{:else if goal}
				{@const id = goal.id}
				<div class="confirm" role="alertdialog" aria-label="Delete this goal?">
					<p>
						Delete this goal, its results and its progress history? This can't be undone. Set a result instead
						to keep it.
					</p>
					<div class="actions">
						<button
							type="button"
							class="danger primary"
							disabled={saving}
							onclick={() => save(() => deleteGoal(id))}>Delete goal</button
						>
						<button type="button" onclick={() => (confirmDelete = false)}>Keep it</button>
					</div>
				</div>
			{/if}
		</form>
	{/if}
</dialog>
