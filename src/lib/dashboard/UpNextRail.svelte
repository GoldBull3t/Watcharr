<script lang="ts">
	import { resolve } from "$app/paths";
	import Icon from "@/lib/Icon.svelte";
	import SpinnerTiny from "@/lib/SpinnerTiny.svelte";
	import tooltip from "@/lib/actions/tooltip";
	import { req } from "@/lib/util/api";
	import { notify } from "@/lib/util/notify";
	import { t } from "@/lib/i18n";
	import type { UpNextItem, WatchedEpisodeSetResponse } from "@/types";

	interface Props {
		items: UpNextItem[];
		onEpisodeWatched?: (
			watchedId?: number,
			resp?: WatchedEpisodeSetResponse,
		) => void;
	}

	let { items = $bindable([]), onEpisodeWatched }: Props = $props();

	let updatingWatchedId: number | null = $state(null);

	async function markEpisodeWatched(item: UpNextItem, e: MouseEvent) {
		e.preventDefault();
		e.stopPropagation();

		updatingWatchedId = item.watchedId;
		const label = `S${String(item.seasonNumber).padStart(2, "0")}E${String(item.episodeNumber).padStart(2, "0")}`;
		const nid = notify({
			type: "loading",
			text: t("upnext.marking", { show: item.showTitle, ep: label }),
		});

		try {
			const resp = await req.post<WatchedEpisodeSetResponse>(
				"/watched/episode",
				{
					watchedId: item.watchedId,
					seasonNumber: item.seasonNumber,
					episodeNumber: item.episodeNumber,
					status: "FINISHED",
				},
			);

			notify({
				id: nid,
				type: "success",
				text: t("upnext.marked", { show: item.showTitle, ep: label }),
			});

			// Optimistic local update: advance episode or remove card if season finished
			if (item.episodesRemaining && item.episodesRemaining > 1) {
				item.episodeNumber += 1;
				item.episodesRemaining -= 1;
				item.episodeName = t("upnext.episode_num", {
					num: item.episodeNumber,
				});
			} else {
				items = items.filter((it) => it.watchedId !== item.watchedId);
			}

			if (onEpisodeWatched) {
				onEpisodeWatched(item.watchedId, resp);
			}
		} catch (err: any) {
			console.error("Failed to mark episode as watched:", err);
			notify({
				id: nid,
				type: "error",
				text: err?.message || t("upnext.mark_failed"),
			});
		} finally {
			updatingWatchedId = null;
		}
	}

	function getBackdropUrl(item: UpNextItem): string | null {
		if (item.episodeStill) {
			return `https://image.tmdb.org/t/p/w780${item.episodeStill}`;
		}
		if (item.showBackdrop) {
			return `https://image.tmdb.org/t/p/w780${item.showBackdrop}`;
		}
		if (item.showPoster) {
			return `https://image.tmdb.org/t/p/w500${item.showPoster}`;
		}
		return null;
	}

	function formatAirDate(d?: string) {
		if (!d) return "";
		const date = new Date(d);
		if (isNaN(date.getTime())) return "";
		return date.toLocaleDateString(undefined, {
			day: "numeric",
			month: "short",
		});
	}
</script>

{#if items && items.length > 0}
	<section class="up-next-section" aria-label={t("upnext.title")}>
		<div class="section-header">
			<div class="title-cluster">
				<h3 class="norm">{t("upnext.title")}</h3>
				<span class="count-badge">{items.length}</span>
			</div>
			<span class="section-subtitle">
				{t("upnext.subtitle")}
			</span>
		</div>

		<div class="up-next-rail small-scrollbar">
			{#each items as item (item.watchedId)}
				{@const bgUrl = getBackdropUrl(item)}
				{@const isUpdating = updatingWatchedId === item.watchedId}

				<a href={resolve(`/tv/${item.showTmdbId}`)} class="up-next-card">
					<div class="card-media">
						{#if bgUrl}
							<img
								src={bgUrl}
								alt={item.episodeName || item.showTitle}
								loading="lazy"
							/>
						{:else}
							<div class="media-fallback">
								<Icon i="tv" wh={32} />
							</div>
						{/if}

						<div class="gradient-overlay"></div>

						<!-- Top Badges -->
						<div class="top-row">
							<span class="ep-pill">
								S{item.seasonNumber} · E{item.episodeNumber}
							</span>

							{#if item.airDate && !item.isAired}
								<span class="status-pill upcoming">
									{t("upnext.premieres", { date: formatAirDate(item.airDate) })}
								</span>
							{:else if item.episodesRemaining > 1}
								<span class="status-pill remaining">
									{t("upnext.remaining_eps", { count: item.episodesRemaining })}
								</span>
							{/if}
						</div>

						<!-- 1-Click Fast Mark As Watched Checkmark -->
						<button
							class="quick-watch-btn"
							class:active={isUpdating}
							disabled={isUpdating}
							onclick={(e) => markEpisodeWatched(item, e)}
							use:tooltip={{
								text: t("upnext.mark_watched_tooltip", {
									ep: `S${item.seasonNumber}E${item.episodeNumber}`,
								}),
								pos: "top",
							}}
						>
							{#if isUpdating}
								<SpinnerTiny />
							{:else}
								<Icon i="check" wh={16} />
							{/if}
						</button>

						<!-- Bottom Meta Details -->
						<div class="card-bottom">
							<span class="show-title" title={item.showTitle}
								>{item.showTitle}</span
							>
							<strong
								class="ep-title"
								title={item.episodeName ||
									t("upnext.episode_num", { num: item.episodeNumber })}
							>
								{item.episodeName ||
									t("upnext.episode_num", { num: item.episodeNumber })}
							</strong>
						</div>
					</div>
				</a>
			{/each}
		</div>
	</section>
{/if}

<style lang="scss">
	.up-next-section {
		position: relative;
		z-index: 1;
		margin-bottom: 24px;
		padding: 0;

		.section-header {
			display: flex;
			align-items: center;
			justify-content: space-between;
			margin-bottom: 14px;
			gap: 8px;
			flex-wrap: wrap;

			.title-cluster {
				display: flex;
				align-items: center;
				gap: 10px;

				h3 {
					font-size: 18px;
					font-weight: 700;
					color: #fff;
					margin: 0;
					letter-spacing: -0.01em;
				}

				.count-badge {
					color: rgba(255, 255, 255, 0.5);
					font-size: 13px;
					font-weight: 500;
				}
			}

			.section-subtitle {
				font-size: 12px;
				color: rgba(255, 255, 255, 0.5);
			}
		}

		.up-next-rail {
			display: flex;
			gap: 14px;
			overflow-x: auto;
			padding-bottom: 8px;
			scroll-behavior: smooth;
			scrollbar-width: thin;
		}

		.up-next-card {
			display: block;
			flex: 0 0 290px;
			text-decoration: none;
			color: inherit;
			border-radius: 12px;
			overflow: hidden;
			background: #12161f;
			border: 1px solid rgba(255, 255, 255, 0.08);
			transition: border-color 160ms ease;

			&:hover {
				border-color: rgba(255, 255, 255, 0.22);

				.card-media img {
					transform: scale(1.04);
				}

				.quick-watch-btn {
					opacity: 1;
					transform: scale(1);
				}
			}

			.card-media {
				position: relative;
				width: 100%;
				height: 164px;
				overflow: hidden;
				display: flex;
				flex-direction: column;
				justify-content: space-between;
				padding: 12px;

				img {
					position: absolute;
					top: 0;
					left: 0;
					width: 100%;
					height: 100%;
					object-fit: cover;
					transition: transform 300ms ease;
					z-index: 0;
				}

				.media-fallback {
					position: absolute;
					top: 0;
					left: 0;
					width: 100%;
					height: 100%;
					background: #181d28;
					display: flex;
					align-items: center;
					justify-content: center;
					color: rgba(255, 255, 255, 0.2);
					z-index: 0;
				}

				.gradient-overlay {
					position: absolute;
					top: 0;
					left: 0;
					width: 100%;
					height: 100%;
					background: linear-gradient(
						180deg,
						rgba(10, 14, 22, 0.65) 0%,
						rgba(10, 14, 22, 0.1) 40%,
						rgba(10, 14, 22, 0.95) 100%
					);
					z-index: 1;
				}

				.top-row {
					position: relative;
					z-index: 2;
					display: flex;
					align-items: center;
					gap: 6px;
					max-width: calc(100% - 40px);
					flex-wrap: wrap;

					.ep-pill,
					.status-pill {
						font-size: 11.5px;
						font-weight: 600;
						color: #fff;
						text-shadow: 0 1px 4px rgba(0, 0, 0, 0.8);
					}

					.status-pill {
						font-weight: 500;
						color: rgba(255, 255, 255, 0.75);

						&::before {
							content: "·";
							margin-right: 6px;
						}

						&.upcoming {
							color: $brand-color;
						}
					}
				}

				.quick-watch-btn {
					position: absolute;
					top: 10px;
					right: 10px;
					z-index: 3;
					display: flex;
					align-items: center;
					justify-content: center;
					width: 32px;
					height: 32px;
					border-radius: 50%;
					background: rgba(0, 0, 0, 0.7);
					border: 1px solid rgba(255, 255, 255, 0.2);
					color: #fff;
					cursor: pointer;
					transition: background-color 160ms ease;
					opacity: 0.85;

					&:hover:not(:disabled) {
						background: #3b9a5c;
						color: #fff;
					}

					&:disabled {
						opacity: 0.6;
						cursor: not-allowed;
					}
				}

				.card-bottom {
					position: relative;
					z-index: 2;
					display: flex;
					flex-direction: column;
					gap: 2px;
					overflow: hidden;

					.show-title {
						font-size: 11px;
						font-weight: 600;
						color: rgba(255, 255, 255, 0.75);
						white-space: nowrap;
						overflow: hidden;
						text-overflow: ellipsis;
					}

					.ep-title {
						font-size: 13.5px;
						font-weight: 700;
						color: #fff;
						white-space: nowrap;
						overflow: hidden;
						text-overflow: ellipsis;
						line-height: 1.3;
					}
				}
			}
		}
	}
</style>
