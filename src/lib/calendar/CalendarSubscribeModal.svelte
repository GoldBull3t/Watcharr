<script lang="ts">
	import Modal from "@/lib/Modal.svelte";
	import Icon from "@/lib/Icon.svelte";
	import SpinnerTiny from "@/lib/SpinnerTiny.svelte";
	import { req } from "@/lib/util/api";
	import { notify } from "@/lib/util/notify";
	import { t } from "@/lib/i18n";

	interface Props {
		open?: boolean;
		typeFilter?: string;
		statusesParam?: string;
		hideWatched?: boolean;
		hideSpoilers?: boolean;
		onClose?: () => void;
	}

	let {
		open = $bindable(false),
		typeFilter = "all",
		statusesParam = "ALL",
		hideWatched = false,
		hideSpoilers = false,
		onClose = undefined,
	}: Props = $props();

	let apiKey = $state("");
	let loading = $state(false);
	let loadError = $state(false);

	$effect(() => {
		if (open && !apiKey && !loading) {
			loading = true;
			loadError = false;
			req
				.get<{ apiKey: string }>("/user/api-key")
				.then((res) => {
					apiKey = res?.apiKey ?? "";
				})
				.catch(() => {
					loadError = true;
				})
				.finally(() => {
					loading = false;
				});
		}
	});

	let feedQuery = $derived.by(() => {
		const params = new URLSearchParams();
		if (apiKey) params.set("token", apiKey);
		if (typeFilter && typeFilter !== "all") params.set("type", typeFilter);
		if (statusesParam && statusesParam !== "ALL") {
			params.set("statuses", statusesParam);
		}
		if (hideWatched) params.set("hideWatched", "true");
		if (hideSpoilers) params.set("hideSpoilers", "true");
		return params.toString();
	});

	let httpsUrl = $derived.by(() => {
		if (!apiKey || typeof window === "undefined") return "";
		return `${window.location.origin}/api/calendar/ics?${feedQuery}`;
	});

	let webcalUrl = $derived.by(() => {
		if (!httpsUrl) return "";
		return httpsUrl.replace(/^https?:\/\//i, "webcal://");
	});

	function handleClose() {
		open = false;
		if (onClose) onClose();
	}

	async function copyUrl(url: string, label: string) {
		if (!url) return;
		try {
			await navigator.clipboard.writeText(url);
			notify({ type: "success", text: label });
		} catch {
			notify({ type: "error", text: t("addon.load_key_error") });
		}
	}
</script>

{#if open}
	<Modal
		title={t("calendar.subscribe_modal_title")}
		desc={t("calendar.subscribe_modal_desc")}
		onClose={handleClose}
		maxWidth="540px"
	>
		<div class="sub-body">
			{#if loading}
				<div class="sub-loading">
					<SpinnerTiny />
					<span>{t("common.loading")}</span>
				</div>
			{:else if loadError || !apiKey}
				<p class="sub-error">{t("addon.load_key_error")}</p>
			{:else}
				<div class="sub-field">
					<label for="ical-https">{t("calendar.subscribe_https_label")}</label>
					<div class="input-row">
						<input id="ical-https" type="text" readonly value={httpsUrl} />
						<button
							type="button"
							class="copy-btn"
							onclick={() =>
								copyUrl(httpsUrl, t("calendar.subscribe_ics_copied"))}
						>
							{t("common.copy")}
						</button>
					</div>
				</div>

				<div class="sub-field">
					<label for="ical-webcal">{t("calendar.subscribe_webcal_label")}</label>
					<div class="input-row">
						<input id="ical-webcal" type="text" readonly value={webcalUrl} />
						<button
							type="button"
							class="copy-btn"
							onclick={() =>
								copyUrl(webcalUrl, t("calendar.subscribe_ics_copied"))}
						>
							{t("common.copy")}
						</button>
					</div>
				</div>

				<div class="sub-actions">
					<a href={webcalUrl} class="open-webcal-btn">
						<Icon i="calendar" wh={15} />
						<span>{t("calendar.subscribe_open_app")}</span>
					</a>
				</div>

				<div class="sub-tips">
					<p>{t("calendar.subscribe_tip_google")}</p>
					<p>{t("calendar.subscribe_tip_apple")}</p>
				</div>
			{/if}
		</div>
	</Modal>
{/if}

<style lang="scss">
	.sub-body {
		display: flex;
		flex-direction: column;
		gap: 14px;
		margin-top: 12px;
	}

	.sub-loading {
		display: flex;
		align-items: center;
		gap: 8px;
		color: $text-muted;
		font-size: 13px;
	}

	.sub-error {
		color: #f87171;
		font-size: 13px;
		margin: 0;
	}

	.sub-field {
		display: flex;
		flex-direction: column;
		gap: 6px;

		label {
			font-size: 12px;
			font-weight: 700;
			color: $text-muted;
			text-transform: uppercase;
			letter-spacing: 0.04em;
		}
	}

	.input-row {
		display: flex;
		gap: 8px;

		input {
			flex: 1;
			min-width: 0;
			font-size: 12px;
			font-family: monospace;
			padding: 8px 10px;
			border-radius: $radius-md;
			border: 1px solid $card-border;
			background: $accent-color;
			color: $text-color;
		}

		.copy-btn {
			flex-shrink: 0;
			padding: 8px 14px;
			font-size: 12px;
			font-weight: 700;
		}
	}

	.sub-actions {
		display: flex;
		justify-content: flex-start;

		.open-webcal-btn {
			display: inline-flex;
			align-items: center;
			gap: 8px;
			padding: 9px 16px;
			border-radius: $radius-md;
			background: $brand-color;
			color: #0b0e14;
			font-weight: 700;
			font-size: 13px;
			text-decoration: none;

			&:hover {
				filter: brightness(1.08);
			}
		}
	}

	.sub-tips {
		display: flex;
		flex-direction: column;
		gap: 4px;
		padding: 10px 12px;
		border-radius: $radius-md;
		background: $accent-color;
		border: 1px solid $card-border;

		p {
			margin: 0;
			font-size: 12px;
			color: $text-muted;
			line-height: 1.4;
		}
	}
</style>
