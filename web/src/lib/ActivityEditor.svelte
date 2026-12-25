<!-- Adds, renames, links or deletes something you do for a sphere. Opens over the check-in. -->
<script lang="ts" module>
	import type { Activity } from './api.ts';

	/** The activity to edit, or the sphere to add one to. */
	export type ActivityTarget = { sphere: string; activity: Activity | null };
</script>

<script lang="ts">
	import {
		createActivity,
		deleteActivity,
		failureText,
		fetchHabits,
		updateActivity,
		type Habit,
		type SaveResult
	} from './api.ts';

	let {
		target = $bindable(),
		onchange
	}: {
		/** What is being edited; null closes the sheet. */
		target: ActivityTarget | null;
		/** Called after a saved change, so the spheres can be loaded again. */
		onchange: () => Promise<unknown>;
	} = $props();

	let dialog = $state<HTMLDialogElement>();
	let saving = $state(false);
	let error = $state<string | null>(null);
	let confirmDelete = $state(false);
	let name = $state('');
	/** The key of the habit that tracks it; empty for none. */
	let habit = $state('');
	let habits = $state.raw<Habit[]>([]);

	const activity = $derived(target?.activity ?? null);
	// Archived habits aren't offered, but the one it has stays.
	const choices = $derived(habits.filter((h) => !h.archived || h.key === activity?.habit));

	$effect(() => {
		if (!dialog) return;
		if (!target) {
			if (dialog.open) dialog.close();
			return;
		}
		name = target.activity?.name ?? '';
		habit = target.activity?.habit ?? '';
		confirmDelete = false;
		error = null;
		if (!dialog.open) dialog.showModal();
		loadHabits();
	});

	async function loadHabits() {
		const res = await fetchHabits();
		if (res.kind === 'ok') habits = res.habits;
		else error = "Couldn't load your habits, so you can't choose another one now.";
	}

	/** Runs a write, reloads the spheres and closes the sheet; on failure it stays open and says why. */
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
		if (!target || !name.trim()) return;
		const { sphere } = target;
		const id = activity?.id;
		const input = { name: name.trim(), habit: habit || null };
		save(() => (id === undefined ? createActivity(sphere, input) : updateActivity(id, input)));
	}

	function close() {
		if (!saving) target = null;
	}
</script>

<dialog
	class="sheet detail"
	bind:this={dialog}
	aria-labelledby="activity-title"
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
				<h2 id="activity-title">{activity ? 'Edit activity' : 'Add activity'}</h2>
				<button type="submit" class="primary" disabled={saving || !name.trim()}
					>{activity ? 'Save' : 'Add'}</button
				>
			</header>
			<label class="field">
				<span>Name</span>
				<!-- svelte-ignore a11y_autofocus -->
				<input bind:value={name} maxlength="60" required autocomplete="off" autofocus={!activity} />
			</label>
			<label class="field">
				<span>Habit (optional)</span>
				<select
					value={habit}
					onchange={(e) => {
						habit = e.currentTarget.value;
						if (!name.trim()) name = choices.find((h) => h.key === habit)?.name ?? '';
					}}
				>
					<option value="">None</option>
					{#each choices as h (h.key)}<option value={h.key}>{h.name}</option>{/each}
					{#if habit && !choices.some((h) => h.key === habit)}<option value={habit}>{habit}</option>{/if}
				</select>
			</label>
			<p class="hint">
				{habit
					? "The check-in shows the days you did this habit, so it won't ask."
					: 'The check-in asks how much of it you did.'}
			</p>

			{#if error}<p class="sheet-error" role="alert">{error}</p>{/if}
			{#if activity && !confirmDelete}
				<div class="actions manage">
					<button type="button" class="danger" disabled={saving} onclick={() => (confirmDelete = true)}
						>Delete</button
					>
				</div>
			{:else if activity}
				{@const id = activity.id}
				<div class="confirm" role="alertdialog" aria-label="Delete this activity?">
					<p>
						Delete this activity and its answers from every check-in? This can't be undone.{#if activity.habit}
							The habit and its days stay.{/if}
					</p>
					<div class="actions">
						<button
							type="button"
							class="danger primary"
							disabled={saving}
							onclick={() => save(() => deleteActivity(id))}>Delete activity</button
						>
						<button type="button" onclick={() => (confirmDelete = false)}>Keep it</button>
					</div>
				</div>
			{/if}
		</form>
	{/if}
</dialog>

<style>
	select {
		font: inherit;
		font-size: 16px; /* 16px keeps iOS from zooming in on focus */
		color: var(--text);
		background: var(--bg);
		border: 0.5px solid var(--border);
		border-radius: 9px;
		padding: 8px 10px;
		min-height: 40px;
	}
</style>
