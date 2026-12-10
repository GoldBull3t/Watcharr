<script lang="ts">
	import { onMount } from "svelte";
	import { resolve } from "$app/paths";
	import Icon from "@/lib/Icon.svelte";
	import { req } from "@/lib/util/api";
	import { t } from "@/lib/i18n";
	import type { FranchiseSummary } from "@/types";

	let sagas = $state<FranchiseSummary[]>([]);

	onMount(async () => {
		try {
			const list = await req.get<FranchiseSummary[]>("/franchise");
			if (Array.isArray(list)) {
				sagas = list
					.filter((f) => f.watchedCount > 0 && f.watchedCount < f.totalItems)
					.sort(
						(a, b) =>
							b.watchedCount / b.totalItems - a.watchedCount / a.totalItems,
					)
					.slice(0, 3);
			}
		} catch {
			// non-blocking
		}
	});
</script>

{#if sagas.length > 0}
	<div class="almost-sagas-section">
		<h4 class="sagas-heading">
			<Icon i="reel" wh={15} />
			<span>{t("profile.sagas_almost")}</span>
		</h4>
		<div class="sagas-row">
			{#each sagas as saga (saga.id)}
				{@const pct = Math.round((saga.watchedCount / saga.totalItems) * 100)}
				<a href={resolve(`/franchise/${saga.id}`)} class="saga-mini-card">
					<div class="saga-top">
						<span class="saga-name">{saga.name}</span>
						<span class="saga-left">
							{t("profile.sagas_left", {
								left: saga.totalItems - saga.watchedCount,
							})}
						</span>
					</div>
					<div class="saga-bar">
						<div class="saga-fill" style={`width:${pct}%`}></div>
					</div>
				</a>
			{/each}
		</div>
	</div>
{/if}

<style lang="scss">
	.almost-sagas-section {
		margin-top: 14px;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	.sagas-heading {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		font-size: 13px;
		font-weight: 600;
		color: $text-muted;
		margin: 0;
	}

	.sagas-row {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
		gap: 10px;
	}

	.saga-mini-card {
		display: flex;
		flex-direction: column;
		gap: 8px;
		padding: 12px 14px;
		border-radius: $radius-md;
		background: $card-bg;
		border: 1px solid $card-border;
		text-decoration: none;
		color: inherit;
		transition: border-color $transition-fast;

		&:hover {
			border-color: $brand-color;
		}
	}

	.saga-top {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 8px;
	}

	.saga-name {
		font-size: 13px;
		font-weight: 600;
		color: $text-color;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.saga-left {
		font-size: 11px;
		font-weight: 600;
		color: $brand-color;
		flex-shrink: 0;
	}

	.saga-bar {
		height: 5px;
		border-radius: $radius-full;
		background: $accent-color;
		overflow: hidden;
	}

	.saga-fill {
		height: 100%;
		background: $brand-color;
		border-radius: $radius-full;
	}
</style>
