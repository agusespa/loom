<!-- The visions for a sphere as cards: tap one to change it in place, or add another. -->
<script lang="ts">
	import AddButton from './AddButton.svelte';
	import {
		createVision,
		deleteVision,
		failureText,
		updateVision,
		type SaveResult,
		type Sphere,
		type Vision
	} from './api.ts';
	import Pencil from './Pencil.svelte';

	let {
		sphere,
		color,
		onchange
	}: {
		sphere: Sphere;
		color: string;
		/** Called after a saved change, so the spheres can be loaded again. */
		onchange: () => Promise<unknown>;
	} = $props();

	/** The id of the vision being changed, or 'new' for one being added. */
	let editing = $state<number | 'new' | null>(null);
	let text = $state('');
	let saving = $state(false);
	let error = $state<string | null>(null);

	/** The last delete or edit, which can be undone until the next change or the sheet closes. */
	let undoable = $state.raw<{ was: Vision; deleted: boolean } | null>(null);

	function edit(id: number | 'new', current = '') {
		if (saving) return;
		editing = id;
		text = current;
		error = null;
	}

	async function save(write: () => Promise<SaveResult>, change: typeof undoable = null) {
		if (saving) return;
		saving = true;
		error = null;
		const res = await write();
		if (res.kind === 'ok') {
			await onchange();
			editing = null;
			undoable = change;
		} else {
			error = failureText(res);
		}
		saving = false;
	}

	function submit(e: SubmitEvent) {
		e.preventDefault();
		const id = editing;
		const value = text.trim();
		if (!value || id === null) return;
		if (id === 'new') {
			save(() => createVision(sphere.key, value));
			return;
		}
		const was = sphere.visions.find((v) => v.id === id);
		if (!was || was.text === value) editing = null;
		else save(() => updateVision(id, value), { was, deleted: false });
	}

	function remove(id: number) {
		const was = sphere.visions.find((v) => v.id === id);
		if (was) save(() => deleteVision(id), { was, deleted: true });
	}

	function undo() {
		if (!undoable) return;
		const { was, deleted } = undoable;
		save(() => (deleted ? createVision(sphere.key, was.text, was.id) : updateVision(was.id, was.text)));
	}

	function onkeydown(e: KeyboardEvent & { currentTarget: HTMLTextAreaElement }) {
		if (e.isComposing) return;
		if (e.key === 'Enter') {
			e.preventDefault(); // one statement, so no line breaks
			e.currentTarget.form?.requestSubmit();
		} else if (e.key === 'Escape') {
			e.preventDefault(); // leaves the sheet open
			if (!saving) editing = null;
		}
	}

	const focus = (el: HTMLTextAreaElement) => {
		el.focus();
		el.setSelectionRange(el.value.length, el.value.length);
	};
</script>

{#snippet form(id: number | 'new')}
	<form class="vision editor" onsubmit={submit}>
		<textarea
			bind:value={text}
			rows="2"
			maxlength="120"
			aria-label={id === 'new' ? 'New vision' : 'Vision'}
			placeholder="I…"
			enterkeyhint="done"
			{onkeydown}
			{@attach focus}></textarea>
		{#if error}<p class="sheet-error" role="alert">{error}</p>{/if}
		<div class="actions">
			{#if id !== 'new'}
				<button type="button" class="danger" disabled={saving} onclick={() => remove(id)}>Delete</button>
			{/if}
			<span class="space"></span>
			<button type="button" disabled={saving} onclick={() => (editing = null)}>Cancel</button>
			<button type="submit" class="primary" disabled={saving || !text.trim()}
				>{id === 'new' ? 'Add' : 'Save'}</button
			>
		</div>
	</form>
{/snippet}

<div class="section-head">
	<h3 class="sheet-sub">Vision</h3>
	<AddButton label="Add a vision" onclick={() => edit('new')} />
</div>
{#if !sphere.visions?.length && editing !== 'new'}
	<p class="empty">The life you want here, one short statement at a time.</p>
{/if}
<ul class="cards" aria-label="Vision" style:--sphere={color}>
	{#each sphere.visions ?? [] as v (v.id)}
		<li>
			{#if editing === v.id}
				{@render form(v.id)}
			{:else}
				<button type="button" class="vision" aria-label="Edit “{v.text}”" onclick={() => edit(v.id, v.text)}>
					<span>{v.text}</span><Pencil />
				</button>
			{/if}
		</li>
	{/each}
</ul>
{#if undoable && editing === null}
	<div class="undo" role="status">
		<span>{undoable.deleted ? 'Vision deleted' : 'Vision changed'}</span>
		<button type="button" disabled={saving} onclick={undo}>Undo</button>
	</div>
	{#if error}<p class="sheet-error" role="alert">{error}</p>{/if}
{/if}
{#if editing === 'new'}
	<div style:--sphere={color}>{@render form('new')}</div>
{/if}

<style>
	.section-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin: 28px 0 12px;
	}

	.section-head .sheet-sub {
		margin: 0;
		font-size: 18px;
		color: var(--text);
	}

	.empty {
		margin: 0;
		font-size: 13px;
		color: var(--muted);
	}

	.cards {
		display: flex;
		flex-direction: column;
		gap: 8px;
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.vision {
		width: 100%;
		padding: 11px 12px;
		border: 0.5px solid var(--border);
		border-left: 3px solid var(--sphere);
		border-radius: 10px;
		background: var(--bg);
	}

	button.vision {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		min-height: 44px;
		font-size: 15px;
		text-align: left;
	}

	.vision span {
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.vision :global(svg) {
		flex: none;
		width: 16px;
		height: 16px;
		color: var(--faint);
	}

	.editor {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	.cards:not(:empty) + div {
		margin-top: 8px;
	}

	.editor .sheet-error {
		margin: 0;
	}

	.undo {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin-top: 8px;
		padding: 4px 4px 4px 12px;
		border-radius: 10px;
		background: var(--tint);
		font-size: 14px;
	}

	.undo button {
		min-height: 40px;
		font-weight: 600;
	}

	.space {
		flex: 1;
	}

	textarea {
		width: 100%;
		font: inherit;
		font-size: 16px; /* 16px keeps iOS from zooming in on focus */
		color: var(--text);
		background: var(--surface);
		border: 0.5px solid var(--border);
		border-radius: 9px;
		padding: 8px 10px;
		resize: none;
	}
</style>
