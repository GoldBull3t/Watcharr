<script lang="ts">
	import { onMount } from "svelte";
	import Icon from "@/lib/Icon.svelte";
	import { req } from "@/lib/util/api";
	import { t } from "@/lib/i18n";
	import type { Media, PaginationResponse } from "@/types";

	let loading = $state(true);
	let remainingHours = $state(0);
	let gameCount = $state(0);

	onMount(async () => {
		try {
			const res = await req.get<PaginationResponse<Media, unknown>>(
				"/watched",
				{
					params: {
						type: "game",
						status: "planned,watching",
						page: 1,
						limit: 100,
					},
				},
			);
			const list = res?.results || [];
			let totalRem = 0;
			let counted = 0;
			for (const m of list) {
				const targetMins = m.timeToBeat?.normally || m.runtime || 0;
				if (targetMins > 0) {
					const targetH = targetMins / 60;
					const played = m.watched?.hoursPlayed || 0;
					totalRem += Math.max(0, targetH - played);
					counted++;
				}
			}
			remainingHours = Math.round(totalRem);
			gameCount = counted;
		} catch {
			// non-blocking widget
		} finally {
			loading = false;
		}
	});
</script>

{#if !loading && gameCount > 0}
	<div class="backlog-burndown-card">
		<div class="burndown-icon">
			<Icon i="gamepad" wh={18} />
		</div>
		<div class="burndown-info">
			<span class="burndown-title">{t("gaming.backlog_title")}</span>
			<span class="burndown-val">
				{t("gaming.backlog_hours", {
					hours: remainingHours,
					count: gameCount,
				})}
			</span>
		</div>
	</div>
{/if}

<style lang="scss">
	.backlog-burndown-card {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 12px 16px;
		border-radius: $radius-md;
		background: $card-bg;
		border: 1px solid $card-border;
		margin-top: 12px;
	}

	.burndown-icon {
		width: 36px;
		height: 36px;
		border-radius: $radius-sm;
		display: flex;
		align-items: center;
		justify-content: center;
		background: $accent-color;
		color: $brand-color;
		flex-shrink: 0;
	}

	.burndown-info {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}

	.burndown-title {
		font-size: 12px;
		font-weight: 600;
		color: $text-muted;
	}

	.burndown-val {
		font-size: 14px;
		font-weight: 700;
		color: $text-color;
	}
</style>
