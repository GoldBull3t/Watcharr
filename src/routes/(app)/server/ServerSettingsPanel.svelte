<script lang="ts">
	import Checkbox from "@/lib/Checkbox.svelte";
	import Spinner from "@/lib/Spinner.svelte";
	import { notify } from "@/lib/util/notify";
	import type {
		Content,
		RadarrSettings,
		ServerConfig,
		SonarrSettings,
	} from "@/types";
	import SonarrModal from "./modals/SonarrModal.svelte";
	import SettingsList from "@/lib/settings/SettingsList.svelte";
	import Setting from "@/lib/settings/Setting.svelte";
	import SettingButton from "@/lib/settings/SettingButton.svelte";
	import RadarrModal from "./modals/RadarrModal.svelte";
	import { getServerFeatures, req } from "@/lib/util/api";
	import Stats from "@/lib/stats/Stats.svelte";
	import Error from "@/lib/Error.svelte";
	import Stat from "@/lib/stats/Stat.svelte";
	import TwitchModal from "./modals/TwitchModal.svelte";
	import RegionDropDown from "@/lib/RegionDropDown.svelte";
	import LanguageDropDown from "@/lib/LanguageDropDown.svelte";
	import TaskScheduleModal from "./modals/TaskScheduleModal.svelte";
	import BackupModal from "./modals/BackupModal.svelte";
	import TrustedHeaderAuthModal from "./modals/TrustedHeaderAuthModal.svelte";
	import OIDCModal from "./modals/OIDCModal.svelte";
	import { userHasPermission } from "@/lib/util/helpers";
	import { UserPermission } from "@/types";
	import { resolve } from "$app/paths";
	import { goto } from "$app/navigation";
	import { i18n } from "@/lib/i18n";

	let isPt = $derived(i18n.currentLocale === "pt");
	let activeSection: "general" | "services" | "maintenance" = $state("general");

	let serverConfig: ServerConfig | undefined = $state();
	let jellyfinOrEmby = $derived(serverConfig?.USE_EMBY ? "Emby" : "Jellyfin");
	let sonarrModalOpen = $state(false);
	let sonarrServerEditing: SonarrSettings | undefined = $state();
	let sonarrModalEditing = $state(false);
	let radarrModalOpen = $state(false);
	let radarrServerEditing: RadarrSettings | undefined = $state();
	let radarrModalEditing = $state(false);
	let twitchModalOpen = $state(false);
	let taskScheduleModalOpen = $state(false);
	let backupModalOpen = $state(false);
	let headerSSOModalOpen = $state(false);
	let oidcModalOpen = $state(false);
	let tvdbkDisabled = $state(false);
	let providerDisabled = $state(false);
	let defaultPermsDisabled = $state(false);

	function toggleDefaultPerm(perm: UserPermission, on: boolean) {
		if (!serverConfig) return;
		let perms =
			serverConfig.DEFAULT_USER_PERMISSIONS ?? UserPermission.PERM_NONE;
		perms = on ? perms | perm : perms & ~perm;
		if (perms === 0) perms = UserPermission.PERM_NONE;
		defaultPermsDisabled = true;
		updateServerConfig("DEFAULT_USER_PERMISSIONS", perms, () => {
			defaultPermsDisabled = false;
		});
	}

	// Disabled vars for disabling inputs until api request completes
	let signupDisabled = $state(false);
	let debugDisabled = $state(false);
	let jfDisabled = $state(false);
	let jfWebhookEnabledDisabled = $state(false);
	let tmdbkDisabled = $state(false);
	let omdbkDisabled = $state(false);
	let mdblistkDisabled = $state(false);
	let steamkDisabled = $state(false);
	let plexHostDisabled = $state(false);
	let countryDisabled = $state(false);
	let languageDisabled = $state(false);
	let useEmbyDisabled = $state(false);
	let overseerrEnabledDisabled = $state(false);
	let overseerrHostDisabled = $state(false);
	let overseerrKeyDisabled = $state(false);
	let overseerrTesting = $state(false);

	async function testOverseerrConnection() {
		if (!serverConfig?.OVERSEERR_HOST || !serverConfig?.OVERSEERR_KEY) {
			notify({ type: "error", text: "Host and API Key must be set to test!" });
			return;
		}
		overseerrTesting = true;
		try {
			const res = await req.post<{ version?: string; commitTag?: string }>(
				"/seerr/test",
				{
					host: serverConfig.OVERSEERR_HOST,
					key: serverConfig.OVERSEERR_KEY,
				},
			);
			notify({
				type: "success",
				text: `Connected to Overseerr/Jellyseerr! Version: ${res.version || res.commitTag || "OK"}`,
			});
		} catch (err) {
			console.error("Overseerr test failed:", err);
			notify({
				type: "error",
				text: "Failed to connect to Overseerr/Jellyseerr. Please check Host and Key.",
			});
		} finally {
			overseerrTesting = false;
		}
	}

	let jellyfinWebhookEndpoint: string | undefined = $derived.by(() => {
		if (
			!serverConfig ||
			!serverConfig.JELLYFIN_WEBHOOK_ENABLED ||
			!serverConfig.JELLYFIN_WEBHOOK_KEY
		) {
			return "Error: Please try reloading the page OR re-toggling the webhook setting to get the address!";
		}
		const route = serverConfig.USE_EMBY ? "emby" : "jellyfin";
		return `${location.protocol}//${location.host}/api/${route}/webhook/${serverConfig.JELLYFIN_WEBHOOK_KEY}`;
	});

	async function getServerConfig() {
		serverConfig = await req.get<ServerConfig>(`/server/config`);
	}

	export function updateServerConfig<K extends keyof ServerConfig>(
		name: K,
		value: ServerConfig[K],
		done?: (respData?: object) => void,
	) {
		if (!serverConfig) {
			console.error("updateServerConfig: No server config to update!");
			notify({ type: "error", text: "No server config to update!" });
			return;
		}
		const originalValue = serverConfig[name];
		const nid = notify({ type: "loading", text: "Updating" });
		let ep = "/server/config";
		if (name === "PLEX_HOST") {
			ep = "/server/config/plex_host";
		} else if (name === "JELLYFIN_WEBHOOK_ENABLED") {
			ep = "/server/config/JELLYFIN_WEBHOOK_ENABLED";
		}
		req
			.postWhole<object>(ep, { key: name, value: value })
			.then((r) => {
				if (r.status === 200) {
					serverConfig![name] = value;
					notify({ id: nid, type: "success", text: "Updated" });
					if (typeof done !== "undefined") done(r?.body);
				}
			})
			.catch((err) => {
				console.error("Failed to update server setting", err);
				notify({ id: nid, type: "error", text: "Couldn't Update" });
				serverConfig![name] = originalValue;
				if (typeof done !== "undefined") done();
			});
	}

	interface ServerStats {
		users: number;
		privateUsers: number;
		watchedMovies: number;
		watchedShows: number;
		watchedSeasons: number;
		watchedGames: number;
		mostWatchedMovie: Content;
		mostWatchedShow: Content;
		mostWatchedGame?: {
			igdbId?: number;
			name?: string;
		};
		activities: number;
	}

	async function getServerStats() {
		return await req.get<ServerStats>("/server/stats");
	}

	let isRepairingContent = $state(false);
	async function repairContentTable() {
		if (isRepairingContent) return;
		isRepairingContent = true;
		const nid = notify({
			type: "loading",
			text: "Repairing content table...",
		});
		try {
			const res = await req.post<{ repaired: number }>(
				"/server/repair-content",
				{},
			);
			notify({
				id: nid,
				type: "success",
				text: `Content table repaired (${res?.repaired ?? 0} entries queued/cleaned)!`,
			});
		} catch (err) {
			console.error("repairContentTable failed:", err);
			notify({
				id: nid,
				type: "error",
				text: "Failed to repair content table",
			});
		} finally {
			isRepairingContent = false;
		}
	}
</script>

<div class="server-panel">
	<Stats>
		{#await getServerStats()}
			<Spinner />
		{:then stats}
			<Stat
				name={isPt ? "Utilizadores" : "Users"}
				value={stats.users}
				href={resolve("/manage_users")}
				large
			/>
			<Stat
				name={isPt ? "Privados" : "Private Users"}
				value={stats.privateUsers}
				large
			/>
			<Stat
				name={isPt ? "Filmes Vistos" : "Watched Movies"}
				value={stats.watchedMovies}
				large
			/>
			<Stat
				name={isPt ? "Séries Vistas" : "Watched Shows"}
				value={stats.watchedShows}
				large
			/>
			<Stat
				name={isPt ? "Temporadas" : "Watched Seasons"}
				value={stats.watchedSeasons}
				large
			/>
			<Stat
				name={isPt ? "Jogos" : "Watched Games"}
				value={stats.watchedGames ?? 0}
				large
			/>
			<Stat
				name={isPt ? "Atividades" : "Activities"}
				value={stats.activities}
				large
			/>
			{#if stats.mostWatchedMovie?.title}
				<Stat
					name={isPt ? "Filme Mais Visto" : "Most Watched Movie"}
					value={stats.mostWatchedMovie.title}
					href={resolve(
						`/movie/${stats.mostWatchedMovie.tmdbId}` as `/movie/${string}`,
					)}
				/>
			{/if}
			{#if stats.mostWatchedShow?.title}
				<Stat
					name={isPt ? "Série Mais Vista" : "Most Watched Show"}
					value={stats.mostWatchedShow.title}
					href={resolve(
						`/tv/${stats.mostWatchedShow.tmdbId}` as `/tv/${string}`,
					)}
				/>
			{/if}
			{#if stats.mostWatchedGame?.name && stats.mostWatchedGame?.igdbId}
				<Stat
					name={isPt ? "Jogo Mais Jogado" : "Most Played Game"}
					value={stats.mostWatchedGame.name}
					href={resolve(
						`/game/${stats.mostWatchedGame.igdbId}` as `/game/${string}`,
					)}
				/>
			{/if}
		{:catch err}
			<Error error={err} pretty="Failed to get server stats!" />
		{/await}
	</Stats>

	<div class="subtabs-bar" role="tablist" aria-label="Server settings sections">
		<button
			type="button"
			role="tab"
			class="subtab-btn"
			class:active={activeSection === "general"}
			aria-selected={activeSection === "general"}
			onclick={() => (activeSection = "general")}
		>
			{isPt ? "Geral & Acesso" : "General & Access"}
		</button>
		<button
			type="button"
			role="tab"
			class="subtab-btn"
			class:active={activeSection === "services"}
			aria-selected={activeSection === "services"}
			onclick={() => (activeSection = "services")}
		>
			{isPt ? "Serviços & Integrações" : "Services & Integrations"}
		</button>
		<button
			type="button"
			role="tab"
			class="subtab-btn"
			class:active={activeSection === "maintenance"}
			aria-selected={activeSection === "maintenance"}
			onclick={() => (activeSection = "maintenance")}
		>
			{isPt ? "Sistema & Manutenção" : "System & Maintenance"}
		</button>
	</div>

	{#await getServerConfig()}
		<Spinner />
	{:then}
		{#if serverConfig}
			<SettingsList>
				{#if activeSection === "general"}
					<h3>{isPt ? "Utilizadores & Acesso" : "Users & Access"}</h3>
					<Setting>
						<SettingButton
							title={isPt ? "Gerir Utilizadores" : "Manage Users"}
							desc={isPt
								? "Ver contas, gerir permissões e remover utilizadores."
								: "View accounts, manage permissions, and remove users."}
							icon="arrow"
							onClick={() => goto(resolve("/manage_users"))}
						/>
					</Setting>
					<Setting
						title={isPt ? "Registo de Contas" : "Signup"}
						desc={isPt
							? "Permitir novos registos com credenciais Watcharr."
							: "Allow signing up with Watcharr credentials."}
						row
					>
						<Checkbox
							name="SIGNUP_ENABLED"
							disabled={signupDisabled}
							value={serverConfig.SIGNUP_ENABLED}
							toggled={(on) => {
								signupDisabled = true;
								updateServerConfig("SIGNUP_ENABLED", on, () => {
									signupDisabled = false;
								});
							}}
						/>
					</Setting>
					<Setting
						title={isPt
							? "Novos Utilizadores Podem Pedir Conteúdo"
							: "New Users Can Request Content"}
						desc={isPt
							? "Permissão padrão para contas novas (Watcharr, Jellyfin, Plex, SSO). Não afeta utilizadores existentes."
							: "Default permission for newly registered users (Watcharr, Jellyfin, Plex, SSO). Doesn't affect existing users."}
						row
					>
						<Checkbox
							name="DEFAULT_PERM_REQUEST_CONTENT"
							disabled={defaultPermsDisabled}
							value={userHasPermission(
								serverConfig.DEFAULT_USER_PERMISSIONS ??
									UserPermission.PERM_NONE,
								UserPermission.PERM_REQUEST_CONTENT,
							)}
							toggled={(on) =>
								toggleDefaultPerm(UserPermission.PERM_REQUEST_CONTENT, on)}
						/>
					</Setting>
					<Setting
						title={isPt
							? "Auto-aprovar Pedidos de Novos Utilizadores"
							: "New Users Requests Auto Approved"}
						desc={isPt
							? "Aprovar automaticamente pedidos de conteúdo de utilizadores recém-registados."
							: "Auto approve content requests of newly registered users."}
						row
					>
						<Checkbox
							name="DEFAULT_PERM_AUTO_APPROVE"
							disabled={defaultPermsDisabled}
							value={userHasPermission(
								serverConfig.DEFAULT_USER_PERMISSIONS ??
									UserPermission.PERM_NONE,
								UserPermission.PERM_REQUEST_CONTENT_AUTO_APPROVE,
							)}
							toggled={(on) =>
								toggleDefaultPerm(
									UserPermission.PERM_REQUEST_CONTENT_AUTO_APPROVE,
									on,
								)}
						/>
					</Setting>
					<Setting>
						<SettingButton
							title={isPt
								? "Autenticação por Cabeçalho Confiável"
								: "Trusted Header Authentication"}
							desc={isPt
								? "Configurar início de sessão único (SSO) via cabeçalhos HTTP."
								: "Configure trusted header single sign-on."}
							icon="arrow"
							onClick={() => {
								headerSSOModalOpen = true;
							}}
						/>
					</Setting>
					<Setting>
						<SettingButton
							title="OpenID Connect (OAuth2)"
							desc={isPt
								? "Configurar início de sessão único (SSO) com um fornecedor OIDC."
								: "Configure single sign-on with an OIDC provider."}
							icon="arrow"
							onClick={() => {
								oidcModalOpen = true;
							}}
						/>
					</Setting>

					<h3>{isPt ? "Região & Metadados" : "Region & Metadata"}</h3>
					<Setting
						title={isPt ? "País Padrão" : "Default Country"}
						desc={isPt
							? "País padrão para novos utilizadores (pode ser alterado por cada utilizador)."
							: "Default country for new users. This can be changed per user and won't affect existing users."}
					>
						<RegionDropDown
							selectedCountry={serverConfig.DEFAULT_COUNTRY}
							disabled={countryDisabled}
							onChange={(c) => {
								countryDisabled = true;
								updateServerConfig("DEFAULT_COUNTRY", c, () => {
									countryDisabled = false;
								});
							}}
						/>
					</Setting>
					<Setting
						title={isPt ? "Idioma Padrão" : "Default Language"}
						desc={isPt
							? "Idioma padrão para metadados TMDB e novos utilizadores."
							: "Default language for TMDB metadata and new users. This can be changed per user and won't affect existing users."}
					>
						<LanguageDropDown
							selectedLanguage={serverConfig.DEFAULT_LANGUAGE}
							disabled={languageDisabled}
							onChange={(l) => {
								languageDisabled = true;
								updateServerConfig("DEFAULT_LANGUAGE", l, () => {
									languageDisabled = false;
								});
							}}
						/>
					</Setting>
					<Setting
						title={isPt ? "Chave TMDB" : "TMDB Key"}
						desc={isPt
							? "Usa a tua própria chave de API do TMDB."
							: "Provide your own TMDB API Key"}
					>
						<input
							type="password"
							placeholder="TMDB Key"
							bind:value={serverConfig.TMDB_KEY}
							onblur={() => {
								tmdbkDisabled = true;
								updateServerConfig("TMDB_KEY", serverConfig!.TMDB_KEY, () => {
									tmdbkDisabled = false;
								});
							}}
							onkeydown={(e) => {
								if (e.key === "Enter") (e.target as HTMLInputElement).blur();
							}}
							disabled={tmdbkDisabled}
						/>
					</Setting>
					<Setting
						title={isPt ? "Chave API TheTVDB" : "TheTVDB API Key"}
						desc={isPt
							? "Opcional: chave API v4 do TheTVDB para usar como fonte de metadados de séries."
							: "Optional: Provide a TheTVDB v4 API key (thetvdb.com) to use TVDB as the TV metadata provider."}
					>
						<input
							type="password"
							placeholder="TheTVDB API Key"
							bind:value={serverConfig.TVDB_KEY}
							onblur={() => {
								tvdbkDisabled = true;
								updateServerConfig(
									"TVDB_KEY",
									serverConfig!.TVDB_KEY ?? "",
									() => {
										tvdbkDisabled = false;
									},
								);
							}}
							onkeydown={(e) => {
								if (e.key === "Enter") (e.target as HTMLInputElement).blur();
							}}
							disabled={tvdbkDisabled}
						/>
					</Setting>
					<Setting
						title={isPt ? "Fonte de Metadados de Séries" : "TV Metadata Provider"}
						desc={isPt
							? "Fonte principal para títulos e sinopses de séries (com fallback para TMDB). Filmes usam sempre TMDB; jogos usam IGDB."
							: "Primary source for TV show titles and descriptions. TheTVDB requires an API key above, and falls back to TMDB if unavailable. Movies always use TMDB; games use IGDB (Twitch credentials in Services)."}
					>
						<select
							value={serverConfig.METADATA_PROVIDER ?? "tmdb"}
							disabled={providerDisabled}
							onchange={(e) => {
								const v = e.currentTarget.value as "tmdb" | "tvdb";
								providerDisabled = true;
								updateServerConfig("METADATA_PROVIDER", v, () => {
									providerDisabled = false;
								});
							}}
						>
							<option value="tmdb">TMDB</option>
							<option value="tvdb" disabled={!serverConfig.TVDB_KEY}
								>TheTVDB</option
							>
						</select>
					</Setting>
					<Setting
						title={isPt ? "Chave API OMDb" : "OMDb API Key"}
						desc={isPt
							? "Opcional: mostra pontuações IMDb, Rotten Tomatoes, Metacritic, bilheteira e prémios."
							: "Optional: Provide an OMDb API Key (omdbapi.com) to display IMDb, Rotten Tomatoes, Metacritic scores, Box Office and Oscars/Awards."}
					>
						<input
							type="password"
							placeholder="OMDb API Key"
							bind:value={serverConfig.OMDB_KEY}
							onblur={() => {
								omdbkDisabled = true;
								updateServerConfig("OMDB_KEY", serverConfig!.OMDB_KEY, () => {
									omdbkDisabled = false;
								});
							}}
							onkeydown={(e) => {
								if (e.key === "Enter") (e.target as HTMLInputElement).blur();
							}}
							disabled={omdbkDisabled}
						/>
					</Setting>
					<Setting
						title={isPt ? "Chave API MDBList" : "MDBList API Key"}
						desc={isPt
							? "Opcional: mostra pontuações Letterboxd, Trakt, Rotten Tomatoes, IMDb e Metacritic."
							: "Optional: Provide an MDBList API Key (mdblist.com) to display Letterboxd, Trakt, Rotten Tomatoes (Critics & Popcornmeter), IMDb and Metacritic scores."}
					>
						<input
							type="password"
							placeholder="MDBList API Key"
							bind:value={serverConfig.MDBLIST_KEY}
							onblur={() => {
								mdblistkDisabled = true;
								updateServerConfig(
									"MDBLIST_KEY",
									serverConfig!.MDBLIST_KEY,
									() => {
										mdblistkDisabled = false;
									},
								);
							}}
							onkeydown={(e) => {
								if (e.key === "Enter") (e.target as HTMLInputElement).blur();
							}}
							disabled={mdblistkDisabled}
						/>
					</Setting>
					<Setting
						title={isPt ? "Chave API Steam Web" : "Steam Web API Key"}
						desc={isPt
							? "Opcional: permite aos utilizadores sincronizar tempo de jogo e conquistas da Steam."
							: "Optional: Provide a Steam Web API Key (partner.steamgames.com) to allow users to sync gaming playtime and achievements."}
					>
						<input
							type="password"
							placeholder="Steam Web API Key"
							bind:value={serverConfig.STEAM_KEY}
							onblur={() => {
								steamkDisabled = true;
								updateServerConfig(
									"STEAM_KEY",
									serverConfig!.STEAM_KEY ?? "",
									() => {
										steamkDisabled = false;
									},
								);
							}}
							onkeydown={(e) => {
								if (e.key === "Enter") (e.target as HTMLInputElement).blur();
							}}
							disabled={steamkDisabled}
						/>
					</Setting>
				{:else if activeSection === "services"}
					<h3>{isPt ? "Servidores de Média" : "Media Servers"}</h3>
					<Setting
						title={isPt ? `Servidor ${jellyfinOrEmby}` : `${jellyfinOrEmby} Host`}
						desc={isPt
							? `Endereço do teu servidor ${jellyfinOrEmby} para ativar a integração.`
							: `Point to your ${jellyfinOrEmby} server to enable related features. Don't change server after already using another.`}
					>
						<input
							type="text"
							placeholder="https://{jellyfinOrEmby.toLowerCase()}.example.com"
							bind:value={serverConfig.JELLYFIN_HOST}
							onblur={() => {
								jfDisabled = true;
								updateServerConfig(
									"JELLYFIN_HOST",
									serverConfig!.JELLYFIN_HOST,
									() => {
										jfDisabled = false;
									},
								);
							}}
							onkeydown={(e) => {
								if (e.key === "Enter") (e.target as HTMLInputElement).blur();
							}}
							disabled={jfDisabled}
						/>
					</Setting>
					<Setting
						title="Webhook {jellyfinOrEmby}"
						desc={isPt
							? `Ativar suporte a webhooks do ${jellyfinOrEmby}?`
							: `Do you want to enable ${jellyfinOrEmby} Webhook support?`}
						row
						handbook="jellyfin-webhook-setup"
					>
						<Checkbox
							name="JELLYFIN_WEBHOOK_ENABLED"
							disabled={jfWebhookEnabledDisabled}
							value={serverConfig.JELLYFIN_WEBHOOK_ENABLED}
							toggled={(on) => {
								jfWebhookEnabledDisabled = true;
								updateServerConfig("JELLYFIN_WEBHOOK_ENABLED", on, (rData) => {
									jfWebhookEnabledDisabled = false;
									if (
										serverConfig &&
										rData &&
										"JELLYFIN_WEBHOOK_KEY" in rData &&
										typeof rData.JELLYFIN_WEBHOOK_KEY === "string"
									) {
										serverConfig.JELLYFIN_WEBHOOK_KEY =
											rData.JELLYFIN_WEBHOOK_KEY;
									}
								});
							}}
						/>
					</Setting>
					{#if serverConfig.JELLYFIN_WEBHOOK_ENABLED}
						<Setting
							title="{jellyfinOrEmby} Webhook Endpoint"
							desc="This is the address you should use when creating the webhook in {jellyfinOrEmby}. Supports native Emby Premiere webhooks as well as the standard Webhooks plugin. This address contains a secret key, don't share it with others!"
						>
							<code>{jellyfinWebhookEndpoint}</code>
						</Setting>
					{/if}
					<Setting
						title={isPt ? "Usar Emby" : "Use Emby"}
						desc={isPt
							? "Ativa o modo nativo Emby com endpoints /api/emby/webhook dedicados."
							: "Enable native Emby mode with dedicated /api/emby/webhook endpoints and branding."}
						row
					>
						<Checkbox
							name="USE_EMBY"
							disabled={useEmbyDisabled}
							value={serverConfig.USE_EMBY}
							toggled={(on) => {
								useEmbyDisabled = true;
								updateServerConfig("USE_EMBY", on, () => {
									useEmbyDisabled = false;
								});
							}}
						/>
					</Setting>
					<Setting
						title={isPt ? "Servidor Plex" : "Plex Host"}
						desc={isPt
							? "Endereço do teu servidor Plex para ativar a integração."
							: "Point to your Plex server to enable related features. Don't change server after already using another."}
					>
						<input
							type="text"
							placeholder="https://plex.example.com"
							bind:value={serverConfig.PLEX_HOST}
							onblur={() => {
								plexHostDisabled = true;
								updateServerConfig(
									"PLEX_HOST",
									serverConfig!.PLEX_HOST,
									(rData) => {
										plexHostDisabled = false;
										serverConfig!.PLEX_MACHINE_ID =
											rData &&
											"PLEX_MACHINE_ID" in rData &&
											rData?.PLEX_MACHINE_ID
												? String(rData?.PLEX_MACHINE_ID)
												: undefined;
									},
								);
							}}
							onkeydown={(e) => {
								if (e.key === "Enter") (e.target as HTMLInputElement).blur();
							}}
							disabled={plexHostDisabled}
						/>
						{#if serverConfig.PLEX_MACHINE_ID}
							<span style="font-size: 10px"
								>Machine Id: {serverConfig.PLEX_MACHINE_ID}</span
							>
						{/if}
					</Setting>

					<h3>{isPt ? "Integrações Externas" : "External Integrations"}</h3>
					<Setting title="Twitch">
						<SettingButton
							title="Twitch"
							desc={isPt
								? "Credenciais da app Twitch para ativar suporte a jogos (via IGDB)."
								: "Twitch application credentials for enabling game support (via IGDB)."}
							icon={serverConfig.TWITCH &&
							Object.keys(serverConfig.TWITCH).length > 0
								? "arrow"
								: "add"}
							onClick={() => {
								twitchModalOpen = true;
							}}
						/>
					</Setting>

					<Setting title="Sonarr">
						{#if serverConfig.SONARR && serverConfig.SONARR?.length > 0}
							{#each serverConfig.SONARR as server (server.name)}
								<SettingButton
									title={server.name}
									desc={`Configure server at ${server.host}`}
									onClick={() => {
										sonarrServerEditing = server;
										sonarrModalEditing = true;
										sonarrModalOpen = true;
									}}
								/>
							{/each}
						{/if}
						<SettingButton
							title="Sonarr"
							desc={isPt ? "Adicionar servidor Sonarr." : "Add a Sonarr server."}
							icon="add"
							onClick={() => {
								let name = "Sonarr";
								if (serverConfig?.SONARR && serverConfig.SONARR.length > 0) {
									name = `Sonarr${serverConfig!.SONARR.length + 1}`;
								}
								sonarrServerEditing = { name };
								sonarrModalEditing = false;
								sonarrModalOpen = true;
							}}
						/>
					</Setting>

					<Setting title="Radarr">
						{#if serverConfig.RADARR && serverConfig.RADARR?.length > 0}
							{#each serverConfig.RADARR as server (server.name)}
								<SettingButton
									title={server.name}
									desc={`Configure server at ${server.host}`}
									onClick={() => {
										radarrServerEditing = server;
										radarrModalEditing = true;
										radarrModalOpen = true;
									}}
								/>
							{/each}
						{/if}
						<SettingButton
							title="Radarr"
							desc={isPt ? "Adicionar servidor Radarr." : "Add a Radarr server."}
							icon="add"
							onClick={() => {
								let name = "Radarr";
								if (serverConfig?.RADARR && serverConfig.RADARR.length > 0) {
									name = `Radarr${serverConfig!.RADARR.length + 1}`;
								}
								radarrServerEditing = { name };
								radarrModalEditing = false;
								radarrModalOpen = true;
							}}
						/>
					</Setting>

					<Setting
						title="Jellyseerr / Overseerr"
						desc={isPt
							? "Liga ao Jellyseerr ou Overseerr para gerir pedidos e verificar disponibilidade."
							: "Connect to Jellyseerr or Overseerr to handle media requests and check real-time availability."}
					>
						<div class="overseerr-stack">
							<div class="overseerr-toggle-row">
								<span>{isPt ? "Ativar Integração" : "Enable Integration"}</span>
								<Checkbox
									name="OVERSEERR_ENABLED"
									disabled={overseerrEnabledDisabled}
									value={serverConfig.OVERSEERR_ENABLED ?? false}
									toggled={(on) => {
										overseerrEnabledDisabled = true;
										updateServerConfig("OVERSEERR_ENABLED", on, () => {
											overseerrEnabledDisabled = false;
											getServerFeatures();
										});
									}}
								/>
							</div>
							<input
								type="text"
								placeholder="Host (e.g. http://jellyseerr:5055 or https://requests.example.com)"
								bind:value={serverConfig.OVERSEERR_HOST}
								onblur={() => {
									overseerrHostDisabled = true;
									updateServerConfig(
										"OVERSEERR_HOST",
										serverConfig!.OVERSEERR_HOST,
										() => {
											overseerrHostDisabled = false;
											getServerFeatures();
										},
									);
								}}
								onkeydown={(e) => {
									if (e.key === "Enter") (e.target as HTMLInputElement).blur();
								}}
								disabled={overseerrHostDisabled}
							/>
							<input
								type="password"
								placeholder="API Key (from Settings > General in Overseerr)"
								bind:value={serverConfig.OVERSEERR_KEY}
								onblur={() => {
									overseerrKeyDisabled = true;
									updateServerConfig(
										"OVERSEERR_KEY",
										serverConfig!.OVERSEERR_KEY,
										() => {
											overseerrKeyDisabled = false;
											getServerFeatures();
										},
									);
								}}
								onkeydown={(e) => {
									if (e.key === "Enter") (e.target as HTMLInputElement).blur();
								}}
								disabled={overseerrKeyDisabled}
							/>
							<div class="overseerr-actions">
								<button
									type="button"
									class="btn"
									disabled={overseerrTesting ||
										!serverConfig.OVERSEERR_HOST ||
										!serverConfig.OVERSEERR_KEY}
									onclick={testOverseerrConnection}
								>
									{overseerrTesting
										? isPt
											? "A testar..."
											: "Testing..."
										: isPt
											? "Testar Ligação"
											: "Test Connection"}
								</button>
								{#if serverConfig.OVERSEERR_HOST && serverConfig.OVERSEERR_KEY}
									<span class="configured-label"
										>{isPt ? "Configurado" : "Configured"}</span
									>
								{/if}
							</div>
						</div>
					</Setting>
				{:else}
					<h3>{isPt ? "Backups & Tarefas" : "Backups & Tasks"}</h3>
					<Setting>
						<SettingButton
							title={isPt
								? "Backups & Recuperação"
								: "Disaster Recovery & Backups"}
							desc={isPt
								? "Gerir backups automáticos, snapshots instantâneos e restauro da base de dados."
								: "Manage automated backups, instant snapshots, and database restoration."}
							icon="arrow"
							onClick={() => {
								backupModalOpen = true;
							}}
						/>
					</Setting>
					<Setting>
						<SettingButton
							title={isPt ? "Agenda de Tarefas" : "Task Schedule"}
							desc={isPt
								? "Ver e configurar a agenda de tarefas em segundo plano."
								: "View and configure server task schedule."}
							icon="arrow"
							onClick={() => {
								taskScheduleModalOpen = true;
							}}
						/>
					</Setting>

					<h3>{isPt ? "Manutenção & Diagnóstico" : "Maintenance & Diagnostics"}</h3>
					<Setting title={isPt ? "Manutenção" : "Maintenance"}>
						<SettingButton
							title={isPt
								? "Reparar Tabela de Conteúdo"
								: "Repair Content Table"}
							desc={isPt
								? "Limpar registos corrompidos e reagendar capas/metadados em falta."
								: "Clean up corrupted records and queue missing posters/metadata for refresh."}
							icon="refresh"
							onClick={repairContentTable}
						/>
					</Setting>
					<Setting
						title={isPt ? "Registos de Depuração (Debug)" : "Debug"}
						desc={isPt
							? "Ativar logs detalhados. Usa apenas ao diagnosticar problemas."
							: "Enable debug logging. Don't keep this on all the time, only use this when trying to resolve an issue."}
						row
					>
						<Checkbox
							name="DEBUG"
							disabled={debugDisabled}
							value={serverConfig.DEBUG}
							toggled={(on) => {
								debugDisabled = true;
								updateServerConfig("DEBUG", on, () => {
									debugDisabled = false;
								});
							}}
						/>
					</Setting>
				{/if}
			</SettingsList>

			{#if taskScheduleModalOpen}
				<TaskScheduleModal onClose={() => (taskScheduleModalOpen = false)} />
			{/if}
			{#if backupModalOpen}
				<BackupModal onClose={() => (backupModalOpen = false)} />
			{/if}
			{#if oidcModalOpen}
				<OIDCModal onClose={() => (oidcModalOpen = false)} />
			{/if}
			{#if headerSSOModalOpen}
				<TrustedHeaderAuthModal
					onClose={() => (headerSSOModalOpen = false)}
				/>
			{/if}
			{#if twitchModalOpen}
				<TwitchModal
					cfg={serverConfig.TWITCH}
					onClose={() => {
						getServerConfig();
						getServerFeatures();
						twitchModalOpen = false;
					}}
				/>
			{/if}
			{#if sonarrModalOpen && sonarrServerEditing}
				<SonarrModal
					servarr={sonarrServerEditing}
					isEditing={sonarrModalEditing}
					onClose={() => {
						getServerConfig();
						getServerFeatures();
						sonarrModalOpen = false;
						sonarrServerEditing = undefined;
					}}
				/>
			{/if}
			{#if radarrModalOpen && radarrServerEditing}
				<RadarrModal
					servarr={radarrServerEditing}
					isEditing={radarrModalEditing}
					onClose={() => {
						getServerConfig();
						getServerFeatures();
						radarrModalOpen = false;
						radarrServerEditing = undefined;
					}}
				/>
			{/if}
		{/if}
	{:catch err}
		<Error error={err} pretty="Failed to load server config!" />
	{/await}
</div>

<style lang="scss">
	.server-panel {
		display: flex;
		flex-direction: column;
		gap: 20px;
		width: 100%;

		h3 {
			font-size: 16px;
			font-weight: 700;
			color: $text-color;
			margin: 14px 0 4px 0;
		}
	}

	.subtabs-bar {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
		padding-bottom: 12px;
		border-bottom: 1px solid rgba(255, 255, 255, 0.08);
	}

	.subtab-btn {
		padding: 7px 14px;
		border-radius: 8px;
		border: 1px solid rgba(255, 255, 255, 0.08);
		background: transparent;
		color: $text-color-accent;
		font-size: 13px;
		font-weight: 600;
		cursor: pointer;
		width: auto;
		transition:
			background-color 140ms ease,
			border-color 140ms ease,
			color 140ms ease;

		&:hover {
			color: $text-color;
			background: rgba(255, 255, 255, 0.05);
		}

		&.active {
			color: #fbbf24;
			background: rgba(245, 158, 11, 0.14);
			border-color: rgba(245, 158, 11, 0.4);
		}
	}

	.overseerr-stack {
		display: flex;
		flex-direction: column;
		gap: 8px;
		width: 100%;
	}

	.overseerr-toggle-row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin-bottom: 4px;

		span {
			font-size: 14px;
			font-weight: 500;
		}
	}

	.overseerr-actions {
		display: flex;
		gap: 10px;
		align-items: center;
		margin-top: 4px;

		.btn {
			padding: 6px 14px;
			font-size: 13px;
			font-weight: 600;
		}

		.configured-label {
			font-size: 12px;
			color: #10b981;
			font-weight: 600;
		}
	}
</style>
