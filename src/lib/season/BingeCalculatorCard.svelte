<script lang="ts">
	import Icon from "@/lib/Icon.svelte";
	import { t } from "@/lib/i18n";
	import type { Media } from "@/types";

	interface Props {
		show: Media;
	}

	let { show }: Props = $props();

	let epsPerDay = $state(2);

	let stats = $derived.by(() => {
		const seasons = show?.seasons || [];
		let totalEps = 0;
		for (const s of seasons) {
			if (s.seasonNumber > 0) {
				totalEps += s.episodeCount || 0;
			}
		}
		if (totalEps === 0) return null;

		const watchedEps = (show?.watched?.watchedEpisodes || []).filter(
			(e) => e.status === "FINISHED" && e.seasonNumber > 0,
		).length;

		const remaining = Math.max(0, totalEps - watchedEps);
		const avgMin =
			show?.episodeRunTime && show.episodeRunTime.length > 0
				? show.episodeRunTime[0]
				: 45;
		const totalHours = Math.max(1, Math.round((remaining * avgMin) / 60));
		const days = Math.max(1, Math.ceil(remaining / epsPerDay));
		const finishDate = new Date();
		finishDate.setDate(finishDate.getDate() + days);

		return {
			remaining,
			totalHours,
			days,
			finishDateStr: finishDate.toLocaleDateString(undefined, {
				day: "numeric",
				month: "short",
			}),
		};
	});
</script>

{#if stats}
	<div class="binge-card">
		<div class="binge-left">
			<span class="binge-title">
				<Icon i="clock" wh={14} />
				{t("binge.title")}
			</span>
			{#if stats.remaining === 0}
				<span class="binge-done">{t("binge.all_done")}</span>
			{:else}
				<span class="binge-meta">
					{t("binge.remaining", {
						eps: stats.remaining,
						hours: stats.totalHours,
					})}
					·
					<strong>
						{t("binge.finish_by", {
							date: stats.finishDateStr,
							days: stats.days,
						})}
					</strong>
				</span>
			{/if}
		</div>

		{#if stats.remaining > 0}
			<div class="binge-pace">
				{#each [1, 2, 3, 5] as pace (pace)}
					<button
						type="button"
						class="pace-btn"
						class:active={epsPerDay === pace}
						onclick={() => (epsPerDay = pace)}
					>
						{pace}
						{t("binge.per_day")}
					</button>
				{/each}
			</div>
		{/if}
	</div>
{/if}

<style lang="scss">
	.binge-card {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 10px;
		padding: 10px 14px;
		border-radius: $radius-md;
		background: $card-bg;
		border: 1px solid $card-border;
	}

	.binge-left {
		display: flex;
		flex-direction: column;
		gap: 3px;
	}

	.binge-title {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		font-size: 12px;
		font-weight: 600;
		color: $text-muted;
	}

	.binge-meta {
		font-size: 13px;
		color: $text-color;
	}

	.binge-done {
		font-size: 13px;
		font-weight: 600;
		color: $success;
	}

	.binge-pace {
		display: flex;
		gap: 4px;
	}

	.pace-btn {
		padding: 4px 8px;
		font-size: 11px;
		font-weight: 600;
		border-radius: $radius-sm;
		border: 1px solid $card-border;
		background: $accent-color;
		color: $text-muted;
		cursor: pointer;

		&.active {
			background: $brand-color;
			border-color: $brand-color;
			color: #0b0e14;
		}
	}
</style>
