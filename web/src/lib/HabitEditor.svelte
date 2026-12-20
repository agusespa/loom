<script lang="ts">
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

	let dialog = $state<HTMLDialogElement>();
	let habits = $state<Habit[] | null>(null);
	let error = $state<string | null>(null);
	let saving = $state(false);
	/** The key of the habit being edited, or null. */
	let editing = $state<string | null>(null);
	/** Whether a new habit is being added. */
	let adding = $state(false);
	let form = $state<HabitInput>({ name: '', target: 3, usual_days: [], archived: false });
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
		saving = false;
		if (res.kind !== 'ok') {
			error = message(res);
			return false;
		}
		await load();
		onchange();
		return true;
	}

	function edit(h: Habit | null) {
		error = null;
		confirmDelete = false;
		if (!h) {
			editing = null;
			adding = true;
			form = { name: '', target: 3, usual_days: [], archived: false };
			return;
		}
		if (editing === h.key) {
			editing = null;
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
		const input = { ...form, name: form.name.trim() };
		const key = editing;
		const ok = await save(() => (key === null ? createHabit(input) : updateHabit(key, input)));
		if (ok) close();
	}

	async function setArchived(h: Habit, value: boolean) {
		const ok = await save(() =>
			updateHabit(h.key, { name: h.name, target: h.target, usual_days: h.usual_days, archived: value })
		);
		if (ok) editing = null;
	}

	function close() {
		editing = null;
		adding = false;
	}

	async function remove(h: Habit) {
		if (await save(() => deleteHabit(h.key))) editing = null;
	}

	/** Moves an active habit up (-1) or down (1) among the active ones. */
	function move(h: Habit, by: -1 | 1) {
		const keys = active.map((x) => x.key);
		const i = keys.indexOf(h.key);
		const j = i + by;
		if (j < 0 || j >= keys.length) return;
		[keys[i], keys[j]] = [keys[j], keys[i]];
		save(() => reorderHabits([...keys, ...archived.map((x) => x.key)]));
	}

	function summary(h: Habit): string {
		const times = h.target === 7 ? 'Every day' : `${h.target}× a week`;
		return h.usual_days.length ? `${times} · ${h.usual_days.map((d) => DAY_LABEL[d]).join(' ')}` : times;
	}
</script>

{#snippet habitForm(h: Habit | null)}
	<form class="habit-form" onsubmit={submit}>
		<label class="field">
			<span>Name</span>
			<!-- svelte-ignore a11y_autofocus -->
			<input bind:value={form.name} maxlength="40" required autocomplete="off" autofocus={!h} />
		</label>
		<div class="field">
			<span id="target-label">Times a week</span>
			<div class="stepper" role="group" aria-labelledby="target-label">
				<button
					type="button"
					aria-label="Fewer"
					disabled={form.target <= 1}
					onclick={() => (form.target -= 1)}>−</button
				>
				<output aria-live="polite">{form.target === 7 ? 'Every day' : form.target}</output>
				<button type="button" aria-label="More" disabled={form.target >= 7} onclick={() => (form.target += 1)}
					>+</button
				>
			</div>
		</div>
		{#if h && form.target !== h.target}
			<p class="hint">From this week on. Past weeks keep {h.target}.</p>
		{/if}
		<div class="field">
			<span id="days-label">Usual days</span>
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
				: 'Planned for you each week. Move them in the grid when a week looks different.'}
		</p>
		{#if h}
			<p class="hint">Automations know it as <code>{h.key}</code>.</p>
		{/if}

		{#if error}<p class="sheet-error" role="alert">{error}</p>{/if}
		<div class="actions">
			<button type="submit" class="primary" disabled={saving || !form.name.trim()}
				>{h ? 'Save' : 'Add'}</button
			>
			<button type="button" onclick={close}>Cancel</button>
			{#if h}
				<span class="spacer"></span>
				<button type="button" disabled={saving} onclick={() => setArchived(h, !h.archived)}
					>{h.archived ? 'Restore' : 'Archive'}</button
				>
				<button type="button" class="danger" disabled={saving} onclick={() => (confirmDelete = true)}
					>Delete</button
				>
			{/if}
		</div>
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

{#snippet row(h: Habit, i: number)}
	<li class:editing={editing === h.key}>
		<div class="habit-row">
			<button type="button" class="habit-main" aria-expanded={editing === h.key} onclick={() => edit(h)}>
				<span class="habit-name">{h.name}</span>
				<span class="habit-sub">{summary(h)}</span>
			</button>
			{#if !h.archived}
				<button
					type="button"
					class="icon"
					aria-label="Move {h.name} up"
					disabled={saving || i === 0}
					onclick={() => move(h, -1)}>↑</button
				>
				<button
					type="button"
					class="icon"
					aria-label="Move {h.name} down"
					disabled={saving || i === active.length - 1}
					onclick={() => move(h, 1)}>↓</button
				>
			{/if}
		</div>
		{#if editing === h.key && current}
			{@render habitForm(current)}
		{/if}
	</li>
{/snippet}

<dialog class="sheet" bind:this={dialog} onclose={() => (open = false)} aria-labelledby="habits-title">
	<header class="sheet-head">
		<h2 id="habits-title">Habits</h2>
		<button type="button" class="primary" onclick={() => (open = false)}>Done</button>
	</header>

	{#if error && ((!editing && !adding) || !habits)}<p class="sheet-error" role="alert">{error}</p>{/if}

	{#if habits}
		<ul class="habit-list">
			{#each active as h, i (h.key)}
				{@render row(h, i)}
			{/each}
		</ul>

		{#if adding}
			<div class="habit-new">{@render habitForm(null)}</div>
		{:else}
			<button type="button" class="add" onclick={() => edit(null)}>+ Add habit</button>
		{/if}

		{#if archived.length}
			<h3 class="sheet-sub">Archived</h3>
			<ul class="habit-list">
				{#each archived as h, i (h.key)}
					{@render row(h, i)}
				{/each}
			</ul>
		{/if}
	{:else if !error}
		<p class="hint">Loading…</p>
	{/if}
</dialog>
