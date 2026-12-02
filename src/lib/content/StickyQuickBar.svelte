<script lang="ts">
	import Icon from "@/lib/Icon.svelte";
	import { t } from "@/lib/i18n";
	import type { Watched, WatchedStatus } from "@/types";
	import { onMount } from "svelte";

	interface Props {
		title: string;
		watched?: Watched;
		isShow?: boolean;
		onStatusChange: (status: WatchedStatus) => Promise<boolean>;
	}

	let { title, watched, isShow = false, onStatusChange }: Props = $props();

	let visible = $state(false);
	let saving = $state(false);

	onMount(() => {
		const onScroll = () => {
			visible = window.scrollY > 420;
		};
		window.addEventListener("scroll", onScroll, { passive: true });
		onScroll();
		return () => window.removeEventListener("scroll", onScroll);
	});

	async function setStatus(status: WatchedStatus) {
		if (saving) return;
		saving = true;
		try {
			await onStatusChange(status);
		} finally {
			saving = false;
		}
	}

	function scrollToTop() {
		window.scrollTo({ top: 0, behavior: "smooth" });
	}
</script>

{#if visible}
	<div
		class="sticky-quick-bar"
		role="region"
		aria-label={t("content.quick_actions")}
	>
		<div class="bar-inner">
			<div class="bar-title-wrap">
				<span class="bar-title" {title}>{title}</span>
				{#if watched?.rating}
					<span class="bar-rating">★ {watched.rating}</span>
				{/if}
			</div>

			<div class="bar-actions">
				{#if isShow}
					<button
						type="button"
						class="quick-status-btn"
						class:active={watched?.status === "WATCHING"}
						disabled={saving}
						onclick={() => setStatus("WATCHING")}
					>
						{t("status.watching")}
					</button>
				{/if}
				<button
					type="button"
					class="quick-status-btn"
					class:active={watched?.status === "PLANNED"}
					disabled={saving}
					onclick={() => setStatus("PLANNED")}
				>
					{t("status.planned")}
				</button>
				<button
					type="button"
					class="quick-status-btn"
					class:active={watched?.status === "FINISHED"}
					disabled={saving}
					onclick={() => setStatus("FINISHED")}
				>
					<Icon i="check" wh={13} />
					<span>{t("status.finished")}</span>
				</button>
				<button
					type="button"
					class="top-btn"
					onclick={scrollToTop}
					aria-label="Back to top"
				>
					<Icon i="chevron" wh={14} facing="up" />
				</button>
			</div>
		</div>
	</div>
{/if}

<style lang="scss">
	.sticky-quick-bar {
		position: fixed;
		bottom: 14px;
		left: 50%;
		transform: translateX(-50%);
		z-index: 90;
		width: min(680px, calc(100vw - 24px));
		background: $card-bg;
		border: 1px solid $card-border;
		border-radius: $radius-md;
		box-shadow: $card-shadow;
		padding: 8px 12px;

		@media screen and (max-width: 768px) {
			bottom: 72px;
		}
	}

	.bar-inner {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
	}

	.bar-title-wrap {
		display: flex;
		align-items: center;
		gap: 8px;
		min-width: 0;
		flex: 1;
	}

	.bar-title {
		font-size: 13px;
		font-weight: 600;
		color: $text-color;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.bar-rating {
		font-size: 12px;
		font-weight: 700;
		color: $brand-color;
		flex-shrink: 0;
	}

	.bar-actions {
		display: flex;
		align-items: center;
		gap: 6px;
		flex-shrink: 0;
	}

	.quick-status-btn {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		padding: 5px 10px;
		border-radius: $radius-sm;
		border: 1px solid $card-border;
		background: $accent-color;
		color: $text-color;
		font-size: 12px;
		font-weight: 500;
		cursor: pointer;
		transition:
			border-color $transition-fast,
			background-color $transition-fast;

		&:hover:not(:disabled) {
			border-color: $brand-color;
		}

		&.active {
			background: $brand-color;
			border-color: $brand-color;
			color: #0b0e14;
			font-weight: 600;
		}
	}

	.top-btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 28px;
		height: 28px;
		border-radius: $radius-sm;
		border: 1px solid $card-border;
		background: transparent;
		color: $text-muted;
		cursor: pointer;

		&:hover {
			color: $text-color;
			border-color: $brand-color;
		}
	}
</style>
