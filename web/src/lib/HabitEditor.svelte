<script lang="ts">
	import Pencil from './Pencil.svelte';
	import HabitOrder from './HabitOrder.svelte';
	import {
		createHabit,
		deleteHabit,
		fetchHabits,
		reorderHabits,
		updateHabit,
		WEEKDAYS,
		type Habit,
		type HabitInput,
		type SaveResult,
		type Weekday
	} from './api.ts';

	let {
		open = $bindable(),
		startAdding,
		today,
		onchange
	}: {
		open: boolean;
		startAdding: boolean;
		/** The tracker's today, YYYY-MM-DD, to tell which usual days are still ahead this week. */
		today: string | undefined;
		/** Called after every saved change, so the week can be loaded again. */
		onchange: () => void;
	} = $props();

	const DAY_LABEL: Record<Weekday, string> = {
		mon: 'Mon',
		tue: 'Tue',
		wed: 'Wed',
		thu: 'Thu',
		fri: 'Fri',
		sat: 'Sat',
		sun: 'Sun'
	};

	let detail = $state<HTMLDialogElement>();
	let dialog = $state<HTMLDialogElement>();
	let habits = $state<Habit[] | null>(null);
	let error = $state<string | null>(null);
	let saving = $state(false);
	/** The key of the habit being edited, or null. */
	let editing = $state<string | null>(null);
	/** Whether a new habit is being added. */
	let adding = $state(false);
	type Draft = Omit<HabitInput, 'target'> & { target: number | undefined };
	const emptyForm = (): Draft => ({ name: '', target: undefined, usual_days: [], archived: false });
	let form = $state<Draft>(emptyForm());
	const validTarget = $derived(
		form.target !== undefined && Number.isInteger(form.target) && form.target >= 1 && form.target <= 7
	);
	let confirmDelete = $state(false);

	const active = $derived(habits?.filter((h) => !h.archived) ?? []);
	const archived = $derived(habits?.filter((h) => h.archived) ?? []);
	const current = $derived(habits?.find((h) => h.key === editing) ?? null);
	/** The days from today to Sunday. */
	const daysLeft = $derived.by(() => {
		if (!today) return WEEKDAYS;
		const i = (new Date(today + 'T12:00:00Z').getUTCDay() + 6) % 7;
		return WEEKDAYS.slice(i);
	});

	/** Whether saving would plan none of the new usual days this week. */
	function startsNextWeek(h: Habit | null): boolean {
		const days = form.usual_days;
		if (!days.length || (h && days.join() === h.usual_days.join())) return false;
		return !days.some((d) => daysLeft.includes(d));
	}

	$effect(() => {
		if (!dialog) return;
		if (open && !dialog.open) {
			dialog.showModal();
			editing = null;
			adding = false;
			error = null;
			if (startAdding) edit(null);
			load();
		} else if (!open && dialog.open) {
			dialog.close();
		}
	});

	$effect(() => {
		if (!detail) return;
		if (open && (adding || current)) {
			if (!detail.open) {
				detail.showModal();
				detail.scrollTop = 0;
			}
		} else if (detail.open) detail.close();
	});

	async function load() {
		const res = await fetchHabits();
		if (res.kind === 'ok') habits = res.habits;
		else error = message(res);
	}

	function message(res: Exclude<SaveResult, { kind: 'ok' }> | { kind: 'error'; status: number }): string {
		if (res.kind === 'expired') return 'Sign in again to save.';
		if (res.kind === 'offline') return "Couldn't reach Loom.";
		return 'message' in res ? res.message : `Loom answered ${res.status}.`;
	}

	/** Runs a write, then reloads the list and the week. Resolves to whether it was saved. */
	async function save(write: () => Promise<SaveResult>): Promise<boolean> {
		if (saving) return false;
		saving = true;
		error = null;
		const res = await write();
		if (res.kind !== 'ok') {
			error = message(res);
			saving = false;
			return false;
		}
		await load();
		saving = false;
		onchange();
		return true;
	}

	function edit(h: Habit | null) {
		if (saving) return;
		error = null;
		confirmDelete = false;
		if (!h) {
			editing = null;
			adding = true;
			form = emptyForm();
			return;
		}
		adding = false;
		editing = h.key;
		form = { name: h.name, target: h.target, usual_days: [...h.usual_days], archived: h.archived };
	}

	function toggleDay(d: Weekday) {
		form.usual_days = form.usual_days.includes(d)
			? form.usual_days.filter((x) => x !== d)
			: WEEKDAYS.filter((x) => x === d || form.usual_days.includes(x));
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (!validTarget || form.target === undefined) return;
		const input: HabitInput = { ...form, target: form.target, name: form.name.trim() };
		const key = editing;
		const ok = await save(() => (key === null ? createHabit(input) : updateHabit(key, input)));
		if (ok) close();
	}

	async function setArchived(h: Habit, value: boolean) {
		const ok = await save(() =>
			updateHabit(h.key, { name: h.name, target: h.target, usual_days: h.usual_days, archived: value })
		);
		if (ok) close();
	}

	function close() {
		if (!saving && detail?.open) detail.close();
		editing = null;
		adding = false;
	}

	async function remove(h: Habit) {
		if (await save(() => deleteHabit(h.key))) close();
	}

	async function move(from: number, to: number) {
		if (!habits || saving) return false;
		const previous = habits;
		const ordered = [...active];
		const [item] = ordered.splice(from, 1);
		ordered.splice(to, 0, item);
		// Keep archived habits in their slots so restoring one preserves its position.
		let index = 0;
		const next = previous.map((h) => (h.archived ? h : ordered[index++]));
		habits = next;
		const ok = await save(() => reorderHabits(next.map((h) => h.key)));
		if (!ok) habits = previous;
		return ok;
	}

	function summary(h: Habit): string {
		const times = h.target === 7 ? 'Every day' : `${h.target}× a week`;
		return h.usual_days.length ? `${times} · ${h.usual_days.map((d) => DAY_LABEL[d]).join(' ')}` : times;
	}
</script>

{#snippet habitForm(h: Habit | null)}
	<form class="habit-form" onsubmit={submit}>
		<header class="sheet-head">
			<button type="button" class="cancel" disabled={saving} onclick={close}>Cancel</button>
			<h2 id="detail-title">{h ? 'Edit habit' : 'Add habit'}</h2>
			<button type="submit" class="primary" disabled={saving || !form.name.trim() || !validTarget}
				>{h ? 'Save' : 'Add'}</button
			>
		</header>
		<label class="field">
			<span>Name</span>
			<!-- svelte-ignore a11y_autofocus -->
			<input bind:value={form.name} maxlength="40" required autocomplete="off" autofocus={!h} />
		</label>
		<label class="field">
			<span>Days per week</span>
			<input
				type="number"
				inputmode="numeric"
				min="1"
				max="7"
				step="1"
				required
				placeholder="1–7"
				bind:value={form.target}
			/>
		</label>
		{#if h && validTarget && form.target !== h.target}
			<p class="hint">Applies from this week. Past weeks keep their targets.</p>
		{/if}
		<div class="field">
			<span id="days-label">Auto-plan days (optional)</span>
			<div class="days" role="group" aria-labelledby="days-label">
				{#each WEEKDAYS as d (d)}
					<button
						type="button"
						class="day"
						aria-pressed={form.usual_days.includes(d)}
						onclick={() => toggleDay(d)}>{DAY_LABEL[d].slice(0, 2)}</button
					>
				{/each}
			</div>
		</div>
		<p class="hint">
			{startsNextWeek(h)
				? 'None of these days are left this week, so they’re planned from next week on.'
				: 'Choose days to plan each week, or leave them blank. This won’t change your target.'}
		</p>
		{#if h}
			<p class="hint">Automations know it as <code>{h.key}</code>.</p>
		{/if}

		{#if error}<p class="sheet-error" role="alert">{error}</p>{/if}
		{#if h && !confirmDelete}
			<div class="actions manage">
				<button type="button" disabled={saving} onclick={() => setArchived(h, !h.archived)}
					>{h.archived ? 'Restore' : 'Archive'}</button
				>
				<button type="button" class="danger" disabled={saving} onclick={() => (confirmDelete = true)}
					>Delete</button
				>
			</div>
		{/if}
		{#if h && confirmDelete}
			<div class="confirm" role="alertdialog" aria-label="Delete {h.name}?">
				<p>
					Delete {h.name}{h.done_days
						? ` and its ${h.done_days} done ${h.done_days === 1 ? 'day' : 'days'}`
						: ''}? This can't be undone. Archive keeps its history instead.
				</p>
				<div class="actions">
					<button type="button" class="danger primary" disabled={saving} onclick={() => remove(h)}
						>Delete {h.name}</button
					>
					<button type="button" onclick={() => (confirmDelete = false)}>Keep it</button>
				</div>
			</div>
		{/if}
	</form>
{/snippet}

{#snippet row(h: Habit)}
	<button type="button" class="habit-main" aria-haspopup="dialog" onclick={() => edit(h)}>
		<span class="habit-name">{h.name}</span>
		<span class="habit-sub">{summary(h)}</span>
	</button>
	<button
		type="button"
		class="edit-habits"
		aria-label="Edit {h.name}"
		aria-haspopup="dialog"
		onclick={() => edit(h)}
	>
		<Pencil />
	</button>
{/snippet}

<dialog class="sheet" bind:this={dialog} onclose={() => (open = false)} aria-labelledby="habits-title">
	<header class="sheet-head">
		<h2 id="habits-title">Habits</h2>
		<button type="button" class="primary" onclick={() => (open = false)}>Done</button>
	</header>
	{#if error && !editing && !adding}<p class="sheet-error" role="alert">{error}</p>{/if}
	{#if habits}
		<HabitOrder habits={active} {saving} {move} children={row} />
		<button type="button" class="add" onclick={() => edit(null)}>+ Add habit</button>
		{#if archived.length}
			<h3 class="sheet-sub">Archived</h3>
			<ul class="habit-list">
				{#each archived as h (h.key)}
					<li class="habit-row">{@render row(h)}</li>
				{/each}
			</ul>
		{/if}
	{:else if !error}
		<p class="hint">Loading…</p>
	{/if}
</dialog>

<dialog
	class="sheet detail"
	bind:this={detail}
	aria-labelledby="detail-title"
	oncancel={(e) => {
		e.preventDefault();
		if (!saving) close();
	}}
>
	{#if adding || current}
		{@render habitForm(current)}
	{/if}
</dialog>
