<!-- The monthly check-in: for each sphere in turn, the visions for it, a score, whether it had enough focus and what would improve it. -->
<script lang="ts">
	import { failureText, putCheckIn, type Focus, type Sphere } from './api.ts';
	import { fmt } from './dates.ts';
	import { FOCUS, latest, look, ofEarlier, ofMonth, PROMPTS, SCALE } from './spheres.ts';

	let {
		target = $bindable(),
		spheres,
		today,
		onchange
	}: {
		/** The keys of the spheres to rate, one after the other; null closes the sheet. */
		target: string[] | null;
		spheres: Sphere[];
		today: string;
		/** Called after each saved sphere, so they can be loaded again. */
		onchange: () => Promise<unknown>;
	} = $props();

	let dialog = $state<HTMLDialogElement>();
	let index = $state(0);
	let saving = $state(false);
	let error = $state<string | null>(null);
	let score = $state<number | null>(null);
	let focus = $state<Focus | null>(null);
	let improve = $state('');

	const find = (key: string | undefined) => spheres.find((s) => s.key === key);
	const sphere = $derived(find(target?.[index]));
	const last = $derived(target !== null && index === target.length - 1);
	const before = $derived(sphere && ofEarlier(sphere.check_ins, today));

	$effect(() => {
		if (!dialog) return;
		if (target && !dialog.open) {
			show(0);
			dialog.showModal();
		} else if (!target && dialog.open) {
			dialog.close();
		}
	});

	function show(i: number) {
		index = i;
		const s = find(target![i])!;
		const now = ofMonth(s.check_ins, today);
		// A new month is rated afresh; only what would improve it carries over, until it's changed.
		score = now?.score ?? null;
		focus = now?.focus ?? null;
		improve = latest(s)?.improve ?? '';
		error = null;
		if (dialog) dialog.scrollTop = 0;
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (!sphere || !score || !focus || saving) return;
		saving = true;
		error = null;
		const res = await putCheckIn(sphere.key, {
			score,
			focus,
			improve: improve.trim()
		});
		if (res.kind === 'ok') {
			await onchange();
			if (last) target = null;
			else show(index + 1);
		} else {
			error = failureText(res);
		}
		saving = false;
	}

	function close() {
		if (!saving) target = null;
	}
</script>

<dialog
	class="sheet detail"
	bind:this={dialog}
	aria-labelledby="check-in-title"
	oncancel={(e) => {
		e.preventDefault();
		close();
	}}
	onclose={() => (target = null)}
>
	{#if target && sphere}
		{@const { color, icon } = look(sphere.key)}
		<form class="habit-form" onsubmit={submit}>
			<header class="sheet-head">
				<button type="button" class="cancel" disabled={saving} onclick={close}>Close</button>
				<h2 id="check-in-title">{fmt(today, { month: 'long' })} check-in</h2>
				{#if target.length > 1}<span class="step">{index + 1} of {target.length}</span>{/if}
			</header>
			<div class="who">
				<span class="badge" style:background={color}>
					<svg viewBox="0 0 24 24" aria-hidden="true"><path d={icon} /></svg>
				</span>
				<div>
					<p class="review-goal">{sphere.name}</p>
					<p class="about">{sphere.about}</p>
				</div>
			</div>
			{#if sphere.visions?.length}
				<div class="field">
					<span id="visions-title">Your vision</span>
					<ul class="visions" aria-labelledby="visions-title" style:--sphere={color}>
						{#each sphere.visions as v (v.id)}<li>{v.text}</li>{/each}
					</ul>
				</div>
			{/if}
			{#if PROMPTS[sphere.key]}
				<div class="field">
					<span id="prompts-title">What good looks like</span>
					<ul class="prompts" aria-labelledby="prompts-title">
						{#each PROMPTS[sphere.key] as prompt (prompt)}<li>{prompt}</li>{/each}
					</ul>
				</div>
			{/if}
			<div class="field">
				<span>How is it going?</span>
				<div class="days" role="group" aria-label="How is it going?">
					{#each SCALE as meaning, i (meaning)}
						<button
							type="button"
							class="day score"
							aria-label="{i + 1}, {meaning}"
							aria-pressed={score === i + 1}
							onclick={() => (score = i + 1)}>{i + 1}</button
						>
					{/each}
				</div>
				<span class="meaning"
					>{score ? SCALE[score - 1] : '1 is unsustainable, 10 is perfect'}{#if before}<span
							>{fmt(before.date, { month: 'long' })}: {before.score}</span
						>{/if}</span
				>
			</div>
			<div class="field">
				<span>How much focus did it get?</span>
				<div class="days" role="group" aria-label="How much focus did it get?">
					{#each FOCUS as [value, text] (value)}
						<button type="button" class="day" aria-pressed={focus === value} onclick={() => (focus = value)}
							>{text}</button
						>
					{/each}
				</div>
			</div>
			<label class="field">
				<span>What would improve it most? (optional)</span>
				<input bind:value={improve} maxlength="200" autocomplete="off" />
			</label>
			<footer class="foot">
				{#if error}
					<p class="sheet-error" role="alert">{error}</p>
				{:else if !score || !focus}
					<p class="about">Pick a score and its focus to go on.</p>
				{/if}
				<div class="actions">
					{#if index > 0}
						<button type="button" disabled={saving} onclick={() => show(index - 1)}>Back</button>
					{/if}
					<button type="submit" class="primary" disabled={saving || !score || !focus}
						>{last ? 'Save' : 'Next'}</button
					>
				</div>
			</footer>
		</form>
	{/if}
</dialog>

<style>
	/* The questions, which head their answers. */
	.field > span:first-child {
		font-size: 16px;
		font-weight: 600;
		color: var(--text);
	}

	.habit-form {
		gap: 22px;
	}

	.field {
		gap: 8px;
	}

	.who {
		display: flex;
		align-items: center;
		gap: 12px;
	}

	.badge {
		flex: none;
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		border-radius: 50%;
	}

	.badge svg {
		width: 24px;
		height: 24px;
		fill: none;
		stroke: #fff;
		stroke-width: 1.8;
		stroke-linecap: round;
		stroke-linejoin: round;
	}

	.about {
		margin: 0;
		font-size: 13px;
		color: var(--muted);
	}

	.visions {
		display: flex;
		flex-direction: column;
		gap: 6px;
		list-style: none;
		margin: 0;
		padding: 0;
		font-size: 15px;
		color: var(--text);
	}

	.visions li {
		padding-left: 10px;
		border-left: 3px solid var(--sphere);
		overflow-wrap: anywhere;
	}

	.step {
		justify-self: end;
		font-size: 13px;
		color: var(--muted);
		font-variant-numeric: tabular-nums;
	}

	/* Stays in reach at the bottom of the sheet, over its padding. */
	.foot {
		position: sticky;
		bottom: calc(-20px - env(safe-area-inset-bottom)); /* sticking stops at the padding otherwise */
		display: flex;
		flex-direction: column;
		gap: 8px;
		margin-bottom: calc(-20px - env(safe-area-inset-bottom));
		padding: 12px 0 calc(14px + env(safe-area-inset-bottom));
		background: var(--surface);
		border-top: 1px solid var(--border);
	}

	.foot .sheet-error {
		margin: 0;
	}

	.foot button {
		min-height: 46px;
		padding-inline: 20px;
	}

	.foot .primary {
		flex: 1;
		font-size: 16px;
	}

	.prompts {
		margin: 0;
		padding-left: 18px;
		font-size: 15px;
		color: var(--text);
	}

	.prompts li + li {
		margin-top: 4px;
	}

	.days .score {
		min-width: 0;
		min-height: 42px;
		padding: 0;
		font-size: 15px;
		font-variant-numeric: tabular-nums;
	}

	.meaning {
		display: flex;
		justify-content: space-between;
	}
</style>
