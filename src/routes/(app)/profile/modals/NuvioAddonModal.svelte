<script lang="ts">
	import { onMount } from "svelte";
	import Modal from "$lib/Modal.svelte";
	import Icon from "$lib/Icon.svelte";
	import { notify } from "$lib/util/notify";
	import { req } from "$lib/util/api";
	import { t } from "@/lib/i18n";

	interface Props {
		open: boolean;
		onClose: () => void;
	}

	interface ApiKeyResponse {
		apiKey: string;
	}

	interface ManifestPreview {
		version?: string;
		catalogs?: unknown[];
	}

	let { open = $bindable(false), onClose }: Props = $props();

	let apiKey = $state<string>("");
	let loading = $state<boolean>(true);
	let copied = $state<boolean>(false);
	let copiedScrobble = $state<boolean>(false);
	let hostUrl = $state<string>("");
	let testing = $state<boolean>(false);
	let testResult = $state<string>("");
	let testError = $state<boolean>(false);

	interface CatalogGroup {
		id: string;
		label: string;
		catalogs: string[];
	}

	const catalogGroups: CatalogGroup[] = [
		{ id: "up_next", label: t("upnext.title"), catalogs: ["up_next_series", "up_next_movies"] },
		{ id: "watching", label: t("status.watching"), catalogs: ["watching_series", "watching_movies"] },
		{ id: "planned", label: t("status.planned"), catalogs: ["planned_series", "planned_movies"] },
		{ id: "finished", label: t("status.finished"), catalogs: ["finished_series", "finished_movies"] },
		{ id: "hold", label: t("status.hold"), catalogs: ["hold_series", "hold_movies"] },
		{ id: "dropped", label: t("status.dropped"), catalogs: ["dropped_series", "dropped_movies"] },
		{ id: "top_rated", label: "★ 8+", catalogs: ["top_rated_series", "top_rated_movies"] },
	];

	let enabledGroups = $state<string[]>(catalogGroups.map((g) => g.id));

	function toggleGroup(id: string) {
		if (enabledGroups.includes(id)) {
			if (enabledGroups.length === 1) return; // keep at least one
			enabledGroups = enabledGroups.filter((g) => g !== id);
		} else {
			enabledGroups = [...enabledGroups, id];
		}
		testResult = "";
	}

	let manifestPath = $derived.by(() => {
		if (!apiKey) return "";
		if (enabledGroups.length === catalogGroups.length) {
			return `/addon/${apiKey}/manifest.json`;
		}
		const cats = catalogGroups
			.filter((g) => enabledGroups.includes(g.id))
			.flatMap((g) => g.catalogs);
		return `/addon/${apiKey}/c/${cats.join(",")}/manifest.json`;
	});

	onMount(async () => {
		hostUrl = window.location.origin;
		await fetchApiKey();
	});

	async function fetchApiKey() {
		loading = true;
		try {
			const res = await req.get<ApiKeyResponse>("/user/api-key");
			if (res && res.apiKey) {
				apiKey = res.apiKey;
			}
		} catch (err) {
			console.error("Failed to load API Key:", err);
			notify({
				text: t("addon.load_key_error"),
				type: "error",
			});
		} finally {
			loading = false;
		}
	}

	async function regenerateApiKey() {
		if (!confirm(t("addon.regen_confirm"))) {
			return;
		}
		loading = true;
		testResult = "";
		try {
			const res = await req.post<ApiKeyResponse>("/user/api-key/regenerate");
			if (res && res.apiKey) {
				apiKey = res.apiKey;
				notify({
					text: t("addon.regen_success"),
					type: "success",
				});
			}
		} catch {
			notify({ text: t("addon.regen_error"), type: "error" });
		} finally {
			loading = false;
		}
	}

	let addonManifestUrl = $derived(
		manifestPath ? `${hostUrl}/api${manifestPath}` : "",
	);

	let addonScrobbleUrl = $derived(
		apiKey ? `${hostUrl}/api/addon/${apiKey}/scrobble` : "",
	);

	let stremioUrl = $derived(
		addonManifestUrl
			? addonManifestUrl.replace(/^https?:\/\//, "stremio://")
			: "",
	);

	function copyUrl() {
		if (!addonManifestUrl) return;
		navigator.clipboard.writeText(addonManifestUrl);
		copied = true;
		notify({
			text: t("addon.copied_manifest"),
			type: "success",
		});
		setTimeout(() => {
			copied = false;
		}, 3000);
	}

	function copyScrobbleUrl() {
		if (!addonScrobbleUrl) return;
		navigator.clipboard.writeText(addonScrobbleUrl);
		copiedScrobble = true;
		notify({
			text: t("addon.copied_scrobble"),
			type: "success",
		});
		setTimeout(() => {
			copiedScrobble = false;
		}, 3000);
	}

	async function testConnection() {
		if (!apiKey || testing) return;
		testing = true;
		testResult = "";
		testError = false;
		try {
			const res = await req.get<ManifestPreview>(manifestPath);
			const ver = res?.version || "1.4.0";
			const count = Array.isArray(res?.catalogs) ? res.catalogs.length : 0;
			testResult = t("addon.test_ok", { version: ver, count });
		} catch {
			testError = true;
			testResult = t("addon.test_fail");
		} finally {
			testing = false;
		}
	}
</script>

{#if open}
	<Modal
		title={t("addon.modal_title")}
		desc={t("addon.modal_desc")}
		{onClose}
		maxWidth="640px"
	>
		<div class="addon-modal-content">
			<div class="banner">
				<div class="badge">{t("addon.badge")}</div>
				<p class="desc">{t("addon.banner_desc")}</p>
			</div>

			<div class="catalogs-preview">
				<span class="catalogs-title"
					>{t("addon.catalogs_title")}</span
				>
				<div class="tags-row">
					{#each catalogGroups as group (group.id)}
						{@const active = enabledGroups.includes(group.id)}
						<button
							type="button"
							class="tag"
							class:active
							onclick={() => toggleGroup(group.id)}
							aria-pressed={active}
						>
							{group.label}
						</button>
					{/each}
				</div>
			</div>

			<div class="section">
				<label class="label" for="addon-url-input">
					{t("addon.manifest_label")}
				</label>
				<div class="url-row">
					<input
						id="addon-url-input"
						class="url-input"
						type="text"
						readonly
						value={loading ? t("addon.loading_key") : addonManifestUrl}
					/>
					<button
						class="copy-btn"
						onclick={copyUrl}
						disabled={loading || !apiKey}
						type="button"
					>
						<Icon i={copied ? "check" : "document"} wh={16} />
						{copied ? t("addon.copied") : t("addon.copy")}
					</button>
				</div>
				{#if addonManifestUrl}
					<div class="links-row">
						<a
							class="sub-link"
							href={addonManifestUrl}
							target="_blank"
							rel="noopener noreferrer"
						>
							<Icon i="website" wh={13} />
							{t("addon.open_browser")}
						</a>
						<a class="sub-link" href={stremioUrl}>
							<Icon i="play" wh={13} />
							{t("addon.install_stremio")}
						</a>
						<button
							type="button"
							class="sub-link test-conn-btn"
							onclick={testConnection}
							disabled={testing || !apiKey}
						>
							<Icon i="check" wh={13} />
							{t("addon.test_connection")}
						</button>
					</div>
				{/if}
				{#if testResult}
					<div class="test-status" class:is-error={testError}>
						{testResult}
					</div>
				{/if}
			</div>

			<div class="section">
				<label class="label" for="addon-scrobble-input">
					{t("addon.scrobble_label")}
				</label>
				<div class="url-row">
					<input
						id="addon-scrobble-input"
						class="url-input"
						type="text"
						readonly
						value={loading ? t("addon.loading_key") : addonScrobbleUrl}
					/>
					<button
						class="copy-btn"
						onclick={copyScrobbleUrl}
						disabled={loading || !apiKey}
						type="button"
					>
						<Icon i={copiedScrobble ? "check" : "document"} wh={16} />
						{copiedScrobble ? t("addon.copied") : t("addon.copy")}
					</button>
				</div>
			</div>

			<div class="instructions-card">
				<h4>{t("addon.howto_title")}</h4>
				<ol>
					<li>{t("addon.howto_step1")}</li>
					<li>{t("addon.howto_step2")}</li>
					<li>{t("addon.howto_step3")}</li>
				</ol>
			</div>

			<div class="actions-row">
				<button
					class="regen-btn"
					onclick={regenerateApiKey}
					disabled={loading}
					type="button"
				>
					<Icon i="refresh" wh={14} />
					{t("addon.regen_btn")}
				</button>
				<button class="close-btn" onclick={onClose} type="button">
					{t("action.close")}
				</button>
			</div>
		</div>
	</Modal>
{/if}

<style>
	.addon-modal-content {
		display: flex;
		flex-direction: column;
		gap: 16px;
		margin-top: 8px;
	}

	.banner {
		background: rgba(245, 158, 11, 0.08);
		border: 1px solid rgba(245, 158, 11, 0.28);
		border-radius: 8px;
		padding: 14px;
	}

	.badge {
		display: inline-block;
		font-size: 10px;
		font-weight: 700;
		letter-spacing: 0.5px;
		background: var(--brand-color, #f59e0b);
		color: #0b0e14;
		padding: 2px 8px;
		border-radius: 4px;
		margin-bottom: 8px;
	}

	.desc {
		font-size: 13px;
		color: var(--text-color);
		margin: 0;
		line-height: 1.4;
	}

	.catalogs-preview {
		display: flex;
		flex-direction: column;
		gap: 6px;
		background: var(--bg-surface-2, rgba(255, 255, 255, 0.02));
		border: 1px solid var(--border-color);
		padding: 10px 12px;
		border-radius: 6px;
	}

	.catalogs-title {
		font-size: 11px;
		font-weight: 600;
		text-transform: uppercase;
		letter-spacing: 0.5px;
		color: var(--text-muted);
	}

	.tags-row {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}

	.tag {
		font-size: 12px;
		background: rgba(255, 255, 255, 0.04);
		color: var(--text-muted);
		border: 1px solid var(--border-color);
		padding: 4px 10px;
		border-radius: 6px;
		font-weight: 500;
		cursor: pointer;
		transition: background-color 120ms ease, border-color 120ms ease, color 120ms ease;
	}

	.tag.active {
		background: rgba(245, 158, 11, 0.14);
		color: var(--text-color);
		border-color: rgba(245, 158, 11, 0.45);
	}

	.section {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}

	.label {
		font-size: 12px;
		font-weight: 600;
		color: var(--text-muted);
	}

	.url-row {
		display: flex;
		gap: 8px;
	}

	.url-input {
		flex: 1;
		background: var(--bg-surface-2, rgba(0, 0, 0, 0.2));
		border: 1px solid var(--border-color);
		color: var(--text-color);
		padding: 8px 12px;
		font-size: 13px;
		font-family: monospace;
		border-radius: 6px;
	}

	.links-row {
		display: flex;
		flex-wrap: wrap;
		gap: 12px 18px;
		margin-top: 4px;
	}

	.sub-link {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-size: 12px;
		color: var(--brand-color, #f59e0b);
		text-decoration: none;
		white-space: nowrap;
		transition: opacity 0.15s ease;
	}

	.sub-link:hover {
		text-decoration: underline;
		opacity: 0.85;
	}

	.copy-btn {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		background: var(--brand-color, #f59e0b);
		color: #0b0e14;
		border: none;
		border-radius: 6px;
		padding: 8px 14px;
		font-size: 13px;
		font-weight: 600;
		cursor: pointer;
		white-space: nowrap;
		transition: opacity 0.15s ease;
	}

	.copy-btn:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}

	.instructions-card {
		background: var(--bg-surface-2, rgba(255, 255, 255, 0.03));
		border: 1px solid var(--border-color);
		border-radius: 8px;
		padding: 14px;
	}

	.instructions-card h4 {
		margin: 0 0 10px 0;
		font-size: 13px;
		font-weight: 600;
	}

	.instructions-card ol {
		margin: 0;
		padding-left: 20px;
		font-size: 12px;
		line-height: 1.6;
		color: var(--text-muted);
	}

	.actions-row {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-top: 8px;
	}

	.regen-btn {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		background: transparent;
		border: 1px solid var(--border-color);
		color: var(--text-muted);
		border-radius: 6px;
		padding: 6px 12px;
		font-size: 12px;
		cursor: pointer;
	}

	.regen-btn:hover {
		color: var(--text-color);
		border-color: var(--text-muted);
	}

	.close-btn {
		background: var(--bg-surface-2, rgba(255, 255, 255, 0.08));
		border: 1px solid var(--border-color);
		color: var(--text-color);
		border-radius: 6px;
		padding: 6px 16px;
		font-size: 13px;
		cursor: pointer;
	}

	.test-conn-btn {
		background: transparent;
		border: none;
		cursor: pointer;
		padding: 0;
		font-family: inherit;
	}

	.test-status {
		margin-top: 8px;
		font-size: 12px;
		font-weight: 600;
		color: #10b981;
	}

	.test-status.is-error {
		color: #ef4444;
	}
</style>
