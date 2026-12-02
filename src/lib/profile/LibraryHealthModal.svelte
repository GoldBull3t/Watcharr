<script lang="ts">
	import { onMount } from "svelte";
	import Modal from "@/lib/Modal.svelte";
	import Spinner from "@/lib/Spinner.svelte";
	import { req } from "@/lib/util/api";
	import { notify } from "@/lib/util/notify";
	import { t } from "@/lib/i18n";

	interface Props {
		onClose: () => void;
	}

	interface HealthResp {
		staleWatchingCount: number;
		staleItems: { id: number; title: string; updatedAt: string }[];
		missingPosterCount: number;
		duplicateCount: number;
	}

	let { onClose }: Props = $props();

	let loading = $state(true);
	let pausing = $state(false);
	let health = $state<HealthResp | undefined>();

	async function loadHealth() {
		loading = true;
		try {
			health = await req.get<HealthResp>("/watched/health-check");
		} catch {
			health = undefined;
		} finally {
			loading = false;
		}
	}

	async function runAutoPause() {
		if (!health || health.staleWatchingCount === 0 || pausing) return;
		pausing = true;
		try {
			const res = await req.post<{ pausedCount: number }>(
				"/watched/auto-pause",
				{},
			);
			notify({
				type: "success",
				text: t("health.auto_paused_done", { count: res?.pausedCount ?? 0 }),
			});
			await loadHealth();
		} catch {
			notify({ type: "error", text: t("discover.load_error") });
		} finally {
			pausing = false;
		}
	}

	onMount(() => {
		loadHealth();
	});
</script>

<Modal
	title={t("health.title")}
	desc={t("health.desc")}
	{onClose}
	maxWidth="520px"
>
	{#if loading}
		<div class="health-loading">
			<Spinner />
		</div>
	{:else if health}
		<div class="health-grid">
			<div class="health-row">
				<span>{t("health.stale", { count: health.staleWatchingCount })}</span>
				{#if health.staleWatchingCount > 0}
					<button
						type="button"
						class="action-btn"
						disabled={pausing}
						onclick={runAutoPause}
					>
						{t("health.auto_pause_btn", {
							count: health.staleWatchingCount,
						})}
					</button>
				{/if}
			</div>
			<div class="health-row">
				<span
					>{t("health.missing_posters", {
						count: health.missingPosterCount,
					})}</span
				>
			</div>
			<div class="health-row">
				<span>{t("health.duplicates", { count: health.duplicateCount })}</span>
			</div>

			{#if health.staleItems.length > 0}
				<ul class="stale-list">
					{#each health.staleItems as item (item.id)}
						<li>
							<span>{item.title}</span>
							<span class="stale-date">{item.updatedAt}</span>
						</li>
					{/each}
				</ul>
			{:else if health.missingPosterCount === 0 && health.duplicateCount === 0}
				<p class="clean-msg">{t("health.clean")}</p>
			{/if}
		</div>
	{/if}
</Modal>

<style lang="scss">
	.health-loading {
		display: flex;
		justify-content: center;
		padding: 24px;
	}

	.health-grid {
		display: flex;
		flex-direction: column;
		gap: 10px;
		margin-top: 12px;
	}

	.health-row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
		padding: 10px 12px;
		border-radius: $radius-sm;
		background: $accent-color;
		border: 1px solid $card-border;
		font-size: 13px;
		color: $text-color;
	}

	.action-btn {
		padding: 5px 10px;
		border-radius: $radius-sm;
		border: none;
		background: $brand-color;
		color: #0b0e14;
		font-size: 12px;
		font-weight: 600;
		cursor: pointer;
	}

	.stale-list {
		list-style: none;
		max-height: 180px;
		overflow-y: auto;
		display: flex;
		flex-direction: column;
		gap: 4px;
		margin: 4px 0 0;
		padding: 0;

		li {
			display: flex;
			justify-content: space-between;
			font-size: 12px;
			padding: 4px 8px;
			color: $text-muted;
		}
	}

	.clean-msg {
		font-size: 13px;
		font-weight: 600;
		color: $success;
		margin: 4px 0 0;
	}
</style>
