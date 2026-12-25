<!-- A flower with a petal per sphere, like the Longevity wheel in Apple Health. A petal grows with its score, over a pale one that stands for a 10. -->
<script lang="ts">
	import type { Sphere } from './api.ts';
	import { CORNER, latest, look, petal, WHEEL } from './spheres.ts';

	let { spheres, onpick }: { spheres: Sphere[]; onpick: (s: Sphere) => void } = $props();

	const ICON = 15;
	const label = $derived(
		spheres
			.map((s) => {
				const c = latest(s);
				return `${s.name} ${c ? `${c.score} out of 10` : 'not rated'}`;
			})
			.join(', ')
	);
</script>

<svg class="wheel" viewBox="0 0 {WHEEL} {WHEEL}" role="img" aria-label={label}>
	{#each spheres as s, i (s.key)}
		{@const { color, icon } = look(s.key)}
		{@const score = latest(s)?.score}
		{@const full = petal(i, spheres.length, 10)}
		<!-- A shortcut for touch: the list under the wheel has a button for each sphere. -->
		<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
		<g style:--c={color} stroke-width={CORNER * 2} onclick={() => onpick(s)} data-sphere={s.key}>
			<path class="petal full" d={full.d} />
			{#if score}<path class="petal" d={petal(i, spheres.length, score).d} />{/if}
			<path
				class="icon"
				class:unrated={!score}
				d={icon}
				transform="translate({full.icon.x - ICON / 2} {full.icon.y - ICON / 2}) scale({ICON / 24})"
			/>
		</g>
	{/each}
</svg>

<style>
	.wheel {
		display: block;
		width: min(100%, 330px);
		margin: 0 auto;
	}

	g {
		cursor: pointer;
	}

	.petal {
		fill: var(--c);
		stroke: var(--c);
		stroke-linejoin: round;
	}

	.full {
		opacity: 0.17;
	}

	.icon {
		fill: none;
		stroke: #fff;
		stroke-width: 2;
		stroke-linecap: round;
		stroke-linejoin: round;
	}

	.unrated {
		stroke: var(--c);
	}
</style>
