<script lang="ts">
	import { resolve } from "$app/paths";
	import { SvelteDate } from "svelte/reactivity";
	import Icon from "@/lib/Icon.svelte";
	import Modal from "@/lib/Modal.svelte";
	import SpinnerTiny from "@/lib/SpinnerTiny.svelte";
	import { t } from "@/lib/i18n";
	import type { CalendarEvent } from "@/types";

	interface Props {
		dateStr: string;
		events: CalendarEvent[];
		markingIds: Record<string, boolean>;
		watchedIds: Record<string, boolean>;
		todayStr: string;
		hideSpoilers?: boolean;
		onClose: () => void;
		onMarkEpisodeWatched: (ev: CalendarEvent, e: MouseEvent) => void;
	}

	let {
		dateStr,
		events,
		markingIds,
		watchedIds,
		todayStr,
		hideSpoilers = false,
		onClose,
		onMarkEpisodeWatched,
	}: Props = $props();

	function getMediaHref(
		ev: CalendarEvent,
	): `${`/${"movie" | "tv"}/${string}`}` {
		return ev.mediaType === "movie"
			? `/movie/${ev.mediaId}`
			: `/tv/${ev.mediaId}`;
	}

	function getPosterSrc(ev: CalendarEvent): string | undefined {
		return ev.posterPath
			? `https://image.tmdb.org/t/p/w200${ev.posterPath}`
			: undefined;
	}
</script>

<Modal
	title={new SvelteDate(dateStr + "T00:00:00").toLocaleDateString(undefined, {
		weekday: "long",
		month: "long",
		day: "numeric",
		year: "numeric",
	})}
	desc={`${events.length} items`}
	{onClose}
	maxWidth="640px"
>
	<div class="day-modal-list small-scrollbar">
		{#each events as ev (ev.id)}
			{@const poster = getPosterSrc(ev)}
			{@const isMarked = Boolean(watchedIds[ev.id] || ev.watched)}
			{@const isMarking = Boolean(markingIds[ev.id])}
			{@const isOverdue =
				ev.releaseDate < todayStr && !isMarked && ev.status !== "FINISHED"}
			{@const maskSpoiler = hideSpoilers && !isMarked && ev.mediaType === "tv"}
			<div class="day-modal-row" class:is-watched={isMarked}>
				<a
					href={resolve(getMediaHref(ev))}
					class="day-modal-item"
					onclick={onClose}
				>
					<div class="modal-item-thumb">
						{#if poster}
							<img src={poster} alt={ev.title} loading="lazy" />
						{:else}
							<div class="thumb-fallback">
								<Icon i={ev.mediaType === "tv" ? "tv" : "film"} wh={22} />
							</div>
						{/if}
					</div>
					<div class="modal-item-info">
						<div class="item-title-row">
							<strong class="item-title">{ev.title}</strong>
							<span
								class="badge {ev.mediaType === 'tv'
									? 'badge-tv'
									: 'badge-movie'}"
							>
								{ev.mediaType === "tv"
									? t("dashboard.type_show")
									: t("dashboard.type_movie")}
							</span>
							{#if ev.isPremiere}
								<span class="badge badge-premiere">
									{ev.premiereType === "series"
										? t("calendar.series_premiere")
										: t("calendar.season_premiere")}
								</span>
							{:else if ev.isFinale}
								<span class="badge badge-finale">
									{t("calendar.season_finale")}
								</span>
							{/if}
							{#if isMarked}
								<span class="badge badge-watched">
									{t("calendar.watched_done")}
								</span>
							{:else if isOverdue}
								<span class="badge badge-overdue">
									{t("calendar.overdue")}
								</span>
							{/if}
						</div>
						{#if ev.episodeNumber}
							<span class="item-ep-badge">
								S{ev.seasonNumber} · E{ev.episodeNumber}
								{#if ev.episodeName && !maskSpoiler}
									— "{ev.episodeName}"
								{:else if maskSpoiler}
									— <span class="spoiler-masked">{t("calendar.spoiler_hidden")}</span>
								{/if}
							</span>
						{/if}
						{#if ev.overview && !maskSpoiler}
							<p class="item-overview">{ev.overview}</p>
						{/if}
					</div>
				</a>

				{#if ev.mediaType === "tv" && ev.episodeNumber && ev.inLibrary}
					<button
						type="button"
						class="modal-watch-btn"
						class:is-done={isMarked}
						disabled={isMarking || isMarked}
						onclick={(e) => onMarkEpisodeWatched(ev, e)}
						title={t("calendar.mark_watched")}
					>
						{#if isMarking}
							<SpinnerTiny />
						{:else}
							<Icon i="check" wh={14} />
						{/if}
						<span>{t("calendar.mark_watched")}</span>
					</button>
				{/if}
			</div>
		{/each}
	</div>
</Modal>

<style lang="scss">
	.day-modal-list {
		display: flex;
		flex-direction: column;
		gap: 10px;
		max-height: 60vh;
		overflow-y: auto;
		margin-top: 12px;
	}

	.day-modal-row {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 10px;
		border-radius: $radius-md;
		background: $accent-color;
		border: 1px solid $card-border;
		transition: border-color $transition-fast;

		&:hover {
			border-color: $brand-color;
		}

		&.is-watched {
			opacity: 0.72;
		}
	}

	.badge-premiere {
		background: rgba(245, 158, 11, 0.18);
		color: #fbbf24;
		border: 1px solid rgba(245, 158, 11, 0.35);
	}

	.badge-finale {
		background: rgba(244, 63, 94, 0.18);
		color: #fb7185;
		border: 1px solid rgba(244, 63, 94, 0.35);
	}

	.badge-watched {
		background: rgba(16, 185, 129, 0.18);
		color: #6ee7b7;
		border: 1px solid rgba(16, 185, 129, 0.35);
	}

	.spoiler-masked {
		font-style: italic;
		opacity: 0.7;
	}

	.day-modal-item {
		display: flex;
		align-items: flex-start;
		gap: 12px;
		flex: 1;
		min-width: 0;
		text-decoration: none;
		color: inherit;
	}

	.modal-item-thumb {
		width: 48px;
		height: 72px;
		border-radius: $radius-sm;
		overflow: hidden;
		flex-shrink: 0;
		background: $bg-color-accent;

		img {
			width: 100%;
			height: 100%;
			object-fit: cover;
		}

		.thumb-fallback {
			width: 100%;
			height: 100%;
			display: flex;
			align-items: center;
			justify-content: center;
			color: $text-muted;
		}
	}

	.modal-item-info {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 4px;

		.item-title-row {
			display: flex;
			align-items: center;
			gap: 6px;
			flex-wrap: wrap;
		}

		.item-title {
			font-size: 14px;
			color: $text-color;
		}

		.badge {
			font-size: 11px;
			font-weight: 600;
			padding: 2px 6px;
			border-radius: $radius-sm;
			background: $bg-color-accent;
			color: $text-muted;
		}

		.badge-overdue {
			background: rgba(245, 158, 11, 0.15);
			color: $warn;
		}

		.item-ep-badge {
			font-size: 12px;
			font-weight: 600;
			color: $brand-color;
		}

		.item-overview {
			font-size: 12px;
			color: $text-muted;
			display: -webkit-box;
			-webkit-line-clamp: 2;
			line-clamp: 2;
			-webkit-box-orient: vertical;
			overflow: hidden;
			margin: 0;
		}
	}

	.modal-watch-btn {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		padding: 6px 10px;
		border-radius: $radius-sm;
		border: 1px solid $card-border;
		background: $card-bg;
		color: $text-color;
		font-size: 12px;
		font-weight: 600;
		cursor: pointer;
		flex-shrink: 0;
		transition:
			background-color $transition-fast,
			border-color $transition-fast;

		&:hover:not(:disabled) {
			border-color: $success;
			color: $success;
		}

		&.is-done {
			background: rgba(16, 185, 129, 0.15);
			border-color: $success;
			color: $success;
		}
	}
</style>
