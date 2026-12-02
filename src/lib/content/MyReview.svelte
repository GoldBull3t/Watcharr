<script lang="ts">
	import type { Watched, WatchedStatus } from "@/types";
	import Rating from "../rating/Rating.svelte";
	import Status from "../Status.svelte";
	import MyThoughts from "./MyThoughts.svelte";
	import Icon from "../Icon.svelte";
	import { req } from "../util/api";
	import { notify } from "../util/notify";
	import { t } from "@/lib/i18n";

	interface Props {
		watched?: Watched;
		contentTitle?: string;
		onRatingChanged: (newRating: number) => Promise<boolean>;
		onStatusChanged: (newStatus: WatchedStatus) => Promise<boolean>;
		onThoughtsChanged: (newThoughts: string) => Promise<boolean>;
	}

	let {
		watched = $bindable(undefined),
		contentTitle,
		onRatingChanged,
		onStatusChanged,
		onThoughtsChanged,
	}: Props = $props();

	let updatingRewatch = $state(false);

	async function updateRewatchCount(delta: number) {
		if (!watched || updatingRewatch) return;
		const current = watched.rewatchCount ?? 0;
		const next = Math.max(0, current + delta);
		if (next === current) return;

		updatingRewatch = true;
		try {
			await req.put(`/watched/${watched.id}`, { rewatchCount: next });
			watched.rewatchCount = next;
		} catch (err) {
			console.error("Failed to update rewatch count:", err);
			notify({ type: "error", text: "Failed to update rewatch count" });
		} finally {
			updatingRewatch = false;
		}
	}
</script>

<div class="review">
	<div class="review-header">
		<span class="review-title">{t("content.log_rating")}</span>
		{#if watched && typeof watched.plays == "number" && watched.plays > 0}
			<span class="plays-badge">
				{watched.plays}
				{watched.plays > 1 ? "Plays" : "Play"}
			</span>
		{/if}
	</div>
	<Rating rating={watched?.rating} onChange={onRatingChanged} />
	<Status status={watched?.status} onChange={onStatusChanged} />
	{#if watched}
		<div class="rewatch-row">
			<span class="rewatch-label">
				<Icon i="refresh" wh={14} />
				<span>{t("content.rewatches")}</span>
			</span>
			<div class="rewatch-stepper">
				<button
					type="button"
					class="plain step-btn"
					disabled={updatingRewatch || (watched.rewatchCount ?? 0) <= 0}
					onclick={() => updateRewatchCount(-1)}
					aria-label="Decrease rewatch count"
				>
					−
				</button>
				<span class="rewatch-val">{watched.rewatchCount ?? 0}</span>
				<button
					type="button"
					class="plain step-btn"
					disabled={updatingRewatch}
					onclick={() => updateRewatchCount(1)}
					aria-label="Increase rewatch count"
				>
					+
				</button>
			</div>
		</div>
		<MyThoughts
			{contentTitle}
			thoughts={watched?.thoughts}
			onChange={onThoughtsChanged}
		/>
	{/if}
</div>

<style lang="scss">
	.review {
		display: flex;
		flex-flow: column;
		gap: 14px;
		width: 100%;
		min-inline-size: 0;
		color: $text-color;
		padding: 20px;
		background: var(--glass-card-bg, rgba(15, 19, 28, 0.86));
		border: 1px solid var(--card-border, rgba(255, 255, 255, 0.08));
		border-radius: 10px;
		box-shadow: 0 8px 24px rgba(0, 0, 0, 0.45);
		backdrop-filter: blur(16px);
		-webkit-backdrop-filter: blur(16px);

		.review-header {
			display: flex;
			align-items: center;
			justify-content: space-between;
			gap: 8px;
			padding-bottom: 10px;
			border-bottom: 1px solid var(--card-border, rgba(255, 255, 255, 0.06));

			.review-title {
				font-size: 11.5px;
				font-weight: 700;
				text-transform: uppercase;
				letter-spacing: 0.06em;
				color: $text-color-accent;
			}
		}

		.plays-badge {
			display: inline-flex;
			align-items: center;
			padding: 2px 8px;
			border-radius: 6px;
			background: var(--accent-color, rgba(255, 255, 255, 0.06));
			border: 1px solid var(--card-border, rgba(255, 255, 255, 0.1));
			font-size: 11px;
			font-weight: 600;
			color: $text-color;
			letter-spacing: 0.03em;
			text-transform: uppercase;
		}

		.rewatch-row {
			display: flex;
			align-items: center;
			justify-content: space-between;
			gap: 10px;
			padding: 8px 12px;
			border-radius: 8px;
			background: var(--accent-color, rgba(255, 255, 255, 0.04));
			border: 1px solid var(--card-border, rgba(255, 255, 255, 0.08));

			.rewatch-label {
				display: inline-flex;
				align-items: center;
				gap: 7px;
				font-size: 12.5px;
				font-weight: 600;
				color: $text-color-accent;
			}

			.rewatch-stepper {
				display: inline-flex;
				align-items: center;
				gap: 6px;

				.step-btn {
					display: inline-flex;
					align-items: center;
					justify-content: center;
					width: 26px;
					height: 26px;
					border-radius: 6px;
					border: 1px solid var(--card-border, rgba(255, 255, 255, 0.12));
					background: var(--card-bg, rgba(255, 255, 255, 0.05));
					color: $text-color;
					font-size: 15px;
					font-weight: 700;
					cursor: pointer;
					transition: all 140ms ease;

					&:hover:not(:disabled) {
						border-color: $brand-color;
						color: $brand-color;
					}

					&:disabled {
						opacity: 0.35;
						cursor: not-allowed;
					}
				}

				.rewatch-val {
					min-width: 22px;
					text-align: center;
					font-size: 13.5px;
					font-weight: 700;
					color: $text-color;
					font-variant-numeric: tabular-nums;
				}
			}
		}

		@media screen and (max-width: 440px) {
			padding: 16px;
		}
	}
</style>
