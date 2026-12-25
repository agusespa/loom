<!-- A round plus that adds to the list whose heading it sits beside. -->
<script lang="ts">
	let { label, popup = false, onclick }: { label: string; popup?: boolean; onclick: () => void } = $props();
</script>

<button type="button" class="plus" aria-label={label} aria-haspopup={popup ? 'dialog' : undefined} {onclick}>
	<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 6v12M6 12h12" /></svg>
</button>

<style>
	/* 44px to tap, 30px to look at; the margins keep the heading's row from growing. */
	button.plus {
		flex: none;
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		margin: -10px -7px -10px 0;
		padding: 0;
		border: 0;
		background: none;
	}

	svg {
		width: 30px;
		height: 30px;
		padding: 5px;
		border-radius: 50%;
		background: var(--tint);
		fill: none;
		stroke: var(--text);
		stroke-width: 2;
		stroke-linecap: round;
	}
</style>
