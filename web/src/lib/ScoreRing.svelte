<!-- The week's adherence as a ring in its grade's color. It fills when it appears and moves with the score. -->
<script lang="ts">
	import { onMount } from 'svelte';

	let {
		adherence,
		grade
	}: {
		/** From 0 to 1. */
		adherence: number;
		/** Picks the color, and always agrees with the headline. */
		grade: 'great' | 'good' | 'mixed' | 'bad' | 'failed';
	} = $props();

	const score = $derived(Math.round(adherence * 100));

	// Drawn empty first, so that the first score has something to fill from.
	let ready = $state(false);
	onMount(() => {
		// Two frames: the empty ring has to be painted before it can move.
		let frame = requestAnimationFrame(() => (frame = requestAnimationFrame(() => (ready = true))));
		return () => cancelAnimationFrame(frame);
	});
	const filled = $derived(ready ? score : 0);
</script>

<div class="ring {grade}" class:full={filled === 100} role="img" aria-label="Score: {score}%">
	<svg viewBox="0 0 88 88" fill="none" stroke-width="8" aria-hidden="true">
		<circle class="disc" cx="44" cy="44" r="44" />
		<circle class="track" cx="44" cy="44" r="40" />
		<!-- At 0 the round end would still show as a dot. -->
		<circle
			class="fill"
			class:none={filled === 0}
			cx="44"
			cy="44"
			r="40"
			pathLength="100"
			stroke-dasharray="100 100"
			stroke-dashoffset={100 - filled}
		/>
	</svg>
	<span class="num">{score}</span>
</div>

<style>
	.ring {
		position: relative;
		flex: none;
		width: var(--ring);
		height: var(--ring);
		border-radius: 50%;
		color: var(--grade);
	}

	/* Light enough to stand out on the disc, whatever the theme. */
	.great {
		--grade: #6ff2c0;
	}
	.good {
		--grade: #cdf56e;
	}
	.mixed {
		--grade: #ffc94d;
	}
	.bad,
	.failed {
		--grade: #ff7a4d;
	}

	svg {
		display: block;
		width: 100%;
		height: 100%;
		transform: rotate(-90deg);
	}

	.disc {
		fill: var(--disc);
	}

	.track {
		stroke: rgba(255, 255, 255, 0.13);
	}

	.fill {
		stroke: currentColor;
		stroke-linecap: round;
		transition:
			stroke-dashoffset 0.9s cubic-bezier(0.22, 0.8, 0.28, 1),
			stroke 0.5s;
	}

	.fill.none {
		stroke-linecap: butt;
	}

	.num {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		color: #fff;
		font-family:
			ui-rounded,
			-apple-system,
			BlinkMacSystemFont,
			'Segoe UI',
			system-ui,
			sans-serif;
		font-size: calc(var(--ring) * 0.31);
		font-weight: 700;
		line-height: 1;
		letter-spacing: -0.03em;
		font-variant-numeric: tabular-nums;
	}

	/*
	 * A perfect week: once the ring has closed, a wave leaves it and a soft glow stays. Only opacity and
	 * transform move, which phones animate without repainting.
	 */
	.ring::before,
	.ring::after {
		content: '';
		position: absolute;
		inset: 0;
		border-radius: 50%;
		opacity: 0;
		pointer-events: none;
	}

	.ring::before {
		box-shadow: 0 0 18px 1px currentColor;
		transition: opacity 0.5s;
	}

	.ring::after {
		border: 2px solid currentColor;
	}

	.full::before {
		opacity: 0.55;
		transition-delay: 0.75s;
	}

	.full::after {
		animation: wave 0.9s 0.75s ease-out;
	}

	@keyframes wave {
		from {
			opacity: 0.8;
			transform: scale(1);
		}
		to {
			opacity: 0;
			transform: scale(1.45);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.fill,
		.ring::before {
			transition: none;
		}

		.full::after {
			animation: none;
		}
	}
</style>
