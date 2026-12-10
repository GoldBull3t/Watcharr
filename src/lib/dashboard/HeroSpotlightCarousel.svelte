<script lang="ts">
	import { resolve } from "$app/paths";
	import Icon from "@/lib/Icon.svelte";
	import { MediaTypeE, type Media } from "@/types";
	import { getMediaLink, getPosterImage, getReleaseYear } from "./mediaHelpers";
	import { formatPublicRating, formatVoteCount } from "@/lib/rating/helpers";
	import { viewTransition } from "@/lib/util/viewTransition.svelte";
	import { t } from "@/lib/i18n";
	import { onDestroy, onMount } from "svelte";

	interface Props {
		items: Media[];
		onItemUpdated?: () => void;
	}

	let { items = [], onItemUpdated }: Props = $props();

	let activeIndex = $state(0);
	let isHovered = $state(false);
	let autoPlayInterval: number | undefined;
	let isCollapsed = $state(false);

	const spotlightItems = $derived.by(() => {
		if (!items || items.length === 0) return [];
		return items.slice(0, 6);
	});

	const activeItem: Media | undefined = $derived(spotlightItems[activeIndex]);

	function nextSlide() {
		if (spotlightItems.length <= 1) return;
		activeIndex = (activeIndex + 1) % spotlightItems.length;
	}

	function goToSlide(idx: number) {
		activeIndex = idx;
	}

	function startAutoPlay() {
		stopAutoPlay();
		if (spotlightItems.length <= 1) return;
		autoPlayInterval = window.setInterval(() => {
			if (!isHovered && !isCollapsed) {
				nextSlide();
			}
		}, 7000);
	}

	function stopAutoPlay() {
		if (autoPlayInterval) {
			clearInterval(autoPlayInterval);
			autoPlayInterval = undefined;
		}
	}

	function toggleCollapse() {
		isCollapsed = !isCollapsed;
		localStorage.setItem(
			"watcharr_hero_spotlight_collapsed",
			isCollapsed ? "true" : "false",
		);
	}

	onMount(() => {
		const saved = localStorage.getItem("watcharr_hero_spotlight_collapsed");
		if (saved === "true") {
			isCollapsed = true;
		}
		startAutoPlay();
	});

	onDestroy(() => {
		stopAutoPlay();
	});

	$effect(() => {
		if (spotlightItems.length > 0 && activeIndex >= spotlightItems.length) {
			activeIndex = 0;
		}
	});

	function getBackdropUrl(m: Media): string | undefined {
		if (!m) return undefined;
		if (m.extBackdropPath) {
			return `https://image.tmdb.org/t/p/w1280${m.extBackdropPath}`;
		}
		// Fallback to poster if backdrop doesn't exist
		return getPosterImage(m);
	}

	function onNavigateToItem(m: Media) {
		let type = "movie";
		let id: number | undefined = m.ids?.tmdb;
		if (m.type === MediaTypeE.tmdbShow) {
			type = "tv";
			id = m.ids?.tmdb;
		} else if (m.type === MediaTypeE.igdbGame) {
			type = "game";
			id = m.ids?.igdb;
		}
		if (type && id) {
			viewTransition.setActive(type, id);
		}
	}
</script>

{#if spotlightItems.length > 0}
	<section
		class="hero-spotlight-container"
		class:collapsed={isCollapsed}
		aria-label={t("dashboard.spotlight_aria")}
		onmouseenter={() => (isHovered = true)}
		onmouseleave={() => (isHovered = false)}
	>
		<!-- Top Bar with Status and Collapse Toggle -->
		<div class="spotlight-top-strip">
			<div class="strip-badge-wrap">
				<span class="strip-label">{t("dashboard.spotlight_title")}</span>
				<span class="strip-count">({spotlightItems.length})</span>
			</div>
			<button
				class="collapse-toggle-btn"
				onclick={toggleCollapse}
				title={isCollapsed
					? t("dashboard.spotlight_expand")
					: t("dashboard.spotlight_minimize")}
				aria-label={isCollapsed
					? t("dashboard.spotlight_expand")
					: t("dashboard.spotlight_minimize")}
			>
				<span class="toggle-text"
					>{isCollapsed
						? t("dashboard.spotlight_show")
						: t("dashboard.spotlight_minimize")}</span
				>
				<span class="toggle-icon" class:rotated={isCollapsed}>
					<Icon i="chevron" wh={14} />
				</span>
			</button>
		</div>

		{#if !isCollapsed && activeItem}
			{@const current = activeItem}
			{@const backdrop = getBackdropUrl(current)}
			{@const poster = getPosterImage(current)}
			{@const link = getMediaLink(current)}
			{@const year = getReleaseYear(current)}
			{@const rating = formatPublicRating(current.rating)}
			{@const voteCount = formatVoteCount(current.ratingCount)}
			{@const typeLabel =
				current.type === MediaTypeE.tmdbMovie
					? t("dashboard.type_movie")
					: current.type === MediaTypeE.tmdbShow
						? t("dashboard.type_show")
						: t("dashboard.type_game")}

			<div class="spotlight-stage">
				<!-- Panoramic Backdrop Layer -->
				<div class="stage-backdrop-wrap">
					{#each spotlightItems as item, idx (item.ids.tmdb || item.ids.igdb || item.name || idx)}
						{@const bg = getBackdropUrl(item)}
						{#if bg}
							<div
								class="backdrop-layer"
								class:active={idx === activeIndex}
								style={`background-image: url('${bg}');`}
							></div>
						{/if}
					{/each}
					<!-- Cinematic Multi-direction Gradient Scrims -->
					<div class="scrim-left"></div>
					<div class="scrim-bottom"></div>
				</div>

				<!-- Content Details Card (Left Overlaid) -->
				<div class="stage-content">
					<p class="meta-line">
						<span>{typeLabel}</span>
						{#if current.watched?.watchingSeason}
							<span>{current.watched.watchingSeason}</span>
						{:else}
							<span>{t("status.watching")}</span>
						{/if}
						{#if year}
							<span>{year}</span>
						{/if}
						{#if rating}
							<span class="rating" title={`${rating} / 10 (${voteCount})`}>
								<Icon i="star" wh={11} />
								{rating}
							</span>
						{/if}
					</p>

					<h2 class="spotlight-title">
						<a href={resolve(link)} onclick={() => onNavigateToItem(current)}
							>{current.name}</a
						>
					</h2>

					{#if current.summary}
						<p class="spotlight-summary">{current.summary}</p>
					{/if}

					<!-- Call to Action Buttons -->
					<div class="spotlight-actions">
						<a
							href={resolve(link)}
							class="btn-primary"
							onclick={() => onNavigateToItem(current)}
						>
							<Icon i="play" wh={16} />
							<span>{t("dashboard.spotlight_continue")}</span>
						</a>
						<a
							href={resolve(link)}
							class="btn-secondary"
							onclick={() => onNavigateToItem(current)}
						>
							<Icon i="arrow" wh={14} facing="right" />
							<span>{t("dashboard.spotlight_details")}</span>
						</a>
					</div>
				</div>

				<!-- Slide Indicator Bars (Bottom Right) -->
				{#if spotlightItems.length > 1}
					<div class="spotlight-indicators">
						{#each spotlightItems as item, idx}
							<button
								class="indicator-pill"
								class:active={idx === activeIndex}
								onclick={() => goToSlide(idx)}
								title={item.name}
								aria-label={`Slide ${idx + 1}: ${item.name}`}
							>
								{#if idx === activeIndex && !isHovered}
									<span class="indicator-timer"></span>
								{/if}
							</button>
						{/each}
					</div>
				{/if}
			</div>
		{/if}
	</section>
{/if}

<style lang="scss">
	.hero-spotlight-container {
		position: relative;
		margin-bottom: 24px;
		border-radius: 12px;
		background: #0d111a;
		border: 1px solid rgba(255, 255, 255, 0.08);
		overflow: hidden;

		&.collapsed {
			margin-bottom: 8px;
			background: transparent;
			border-color: transparent;

			.spotlight-top-strip {
				padding-left: 0;
				padding-right: 0;
				border-bottom: none;
			}
		}
	}

	.spotlight-top-strip {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 10px 18px;
		background: transparent;
		border-bottom: 1px solid rgba(255, 255, 255, 0.06);

		.strip-badge-wrap {
			display: flex;
			align-items: center;
			gap: 8px;

			.strip-label {
				font-size: 13px;
				font-weight: 600;
				color: rgba(255, 255, 255, 0.85);
			}

			.strip-count {
				font-size: 11px;
				font-weight: 600;
				color: rgba(255, 255, 255, 0.5);
			}
		}

		.collapse-toggle-btn {
			display: inline-flex;
			align-items: center;
			gap: 6px;
			background: transparent;
			border: none;
			color: rgba(255, 255, 255, 0.55);
			font-size: 11.5px;
			font-weight: 600;
			cursor: pointer;
			padding: 2px 8px;
			border-radius: 6px;
			transition: all 120ms ease;

			&:hover {
				color: #ffffff;
				background: rgba(255, 255, 255, 0.07);
			}

			.toggle-icon {
				display: inline-flex;
				transition: transform 200ms ease;

				&.rotated {
					transform: rotate(180deg);
				}
			}
		}
	}

	.spotlight-stage {
		position: relative;
		min-height: 340px;
		height: 380px;
		display: flex;
		align-items: center;
		overflow: hidden;

		@media (max-width: 768px) {
			height: 320px;
			min-height: 300px;
		}

		@media (max-width: 500px) {
			height: 290px;
		}
	}

	.stage-backdrop-wrap {
		position: absolute;
		inset: 0;
		overflow: hidden;
		pointer-events: none;

		.backdrop-layer {
			position: absolute;
			inset: 0;
			background-size: cover;
			background-position: center 25%;
			opacity: 0;
			transform: scale(1.02);
			transition:
				opacity 700ms cubic-bezier(0.4, 0, 0.2, 1),
				transform 7000ms linear;

			&.active {
				opacity: 1;
				transform: scale(1.05);
			}
		}

		.scrim-left {
			position: absolute;
			inset: 0;
			background: linear-gradient(
				to right,
				rgba(11, 14, 22, 0.98) 0%,
				rgba(11, 14, 22, 0.92) 35%,
				rgba(11, 14, 22, 0.6) 65%,
				rgba(11, 14, 22, 0.15) 100%
			);

			@media (max-width: 768px) {
				background: linear-gradient(
					to right,
					rgba(11, 14, 22, 0.98) 0%,
					rgba(11, 14, 22, 0.88) 70%,
					rgba(11, 14, 22, 0.5) 100%
				);
			}
		}

		.scrim-bottom {
			position: absolute;
			bottom: 0;
			left: 0;
			right: 0;
			height: 140px;
			background: linear-gradient(
				to top,
				rgba(11, 14, 22, 1) 0%,
				rgba(11, 14, 22, 0) 100%
			);
		}

	}

	.stage-content {
		position: relative;
		z-index: 2;
		padding: 32px 64px;
		max-width: 660px;
		display: flex;
		flex-direction: column;
		gap: 12px;

		@media (max-width: 768px) {
			padding: 24px;
			max-width: 100%;
		}

		@media (max-width: 500px) {
			padding: 18px;
			gap: 10px;
		}

		.meta-line {
			display: flex;
			align-items: center;
			flex-wrap: wrap;
			gap: 0;
			margin: 0;
			font-size: 12.5px;
			font-weight: 500;
			color: rgba(255, 255, 255, 0.65);

			span + span::before {
				content: "·";
				margin: 0 8px;
				color: rgba(255, 255, 255, 0.35);
			}

			.rating {
				display: inline-flex;
				align-items: center;
				gap: 4px;
				color: rgba(255, 255, 255, 0.9);

				:global(svg) {
					fill: $brand-color;
				}
			}
		}

		.spotlight-title {
			margin: 0;
			font-size: 32px;
			font-weight: 800;
			letter-spacing: -0.025em;
			line-height: 1.18;
			text-shadow: 0 2px 14px rgba(0, 0, 0, 0.8);

			@media (max-width: 768px) {
				font-size: 26px;
			}

			@media (max-width: 500px) {
				font-size: 22px;
			}

			a {
				color: #ffffff;
				text-decoration: none;
				transition: color 140ms ease;

				&:hover {
					color: $brand-color;
				}
			}
		}

		.spotlight-summary {
			margin: 0;
			color: rgba(255, 255, 255, 0.78);
			font-size: 13.5px;
			line-height: 1.5;
			display: -webkit-box;
			-webkit-line-clamp: 3;
			line-clamp: 3;
			-webkit-box-orient: vertical;
			overflow: hidden;
			text-shadow: 0 1px 8px rgba(0, 0, 0, 0.7);

			@media (max-width: 500px) {
				-webkit-line-clamp: 2;
				line-clamp: 2;
				font-size: 12.5px;
			}
		}

		.spotlight-actions {
			display: flex;
			align-items: center;
			gap: 10px;
			margin-top: 6px;

			.btn-primary {
				display: inline-flex;
				align-items: center;
				gap: 8px;
				padding: 9px 18px;
				border-radius: 8px;
				background: $brand-color;
				color: #0b0e14;
				font-size: 13px;
				font-weight: 600;
				letter-spacing: 0.01em;
				text-decoration: none;
				box-shadow: 0 1px 3px rgba(0, 0, 0, 0.2);
				transition:
					filter 140ms ease,
					opacity 140ms ease;

				&:hover {
					filter: brightness(1.06);
				}
			}

			.btn-secondary {
				display: inline-flex;
				align-items: center;
				gap: 6px;
				padding: 10px 16px;
				border-radius: 9px;
				background: rgba(255, 255, 255, 0.08);
				border: 1px solid rgba(255, 255, 255, 0.14);
				color: #ffffff;
				font-size: 13.5px;
				font-weight: 600;
				text-decoration: none;
				transition: all 140ms ease;

				&:hover {
					background: rgba(255, 255, 255, 0.16);
					border-color: rgba(255, 255, 255, 0.28);
				}
			}
		}
	}


	.spotlight-indicators {
		position: absolute;
		bottom: 18px;
		right: 24px;
		z-index: 5;
		display: flex;
		align-items: center;
		gap: 6px;

		@media (max-width: 500px) {
			bottom: 12px;
			right: 14px;
		}

		.indicator-pill {
			position: relative;
			height: 5px;
			width: 24px;
			border-radius: 999px;
			background: rgba(255, 255, 255, 0.2);
			border: none;
			padding: 0;
			cursor: pointer;
			overflow: hidden;
			transition: all 200ms ease;

			&.active {
				width: 44px;
				background: rgba(255, 255, 255, 0.35);

				.indicator-timer {
					display: block;
					height: 100%;
					width: 100%;
					background: $brand-color;
					animation: indicatorProgress 7000ms linear forwards;
				}
			}

			&:hover:not(.active) {
				background: rgba(255, 255, 255, 0.45);
			}
		}

		@keyframes indicatorProgress {
			from {
				transform: translateX(-100%);
			}
			to {
				transform: translateX(0%);
			}
		}
	}
</style>
