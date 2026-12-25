<!-- The round X at the end of a sheet's header. -->
<script lang="ts">
	let { onclick }: { onclick: () => void } = $props();
</script>

<button type="button" class="sheet-close" aria-label="Close" {onclick}>
	<svg viewBox="0 0 14 14" aria-hidden="true"><path d="M2 2l10 10M12 2 2 12" /></svg>
</button>
