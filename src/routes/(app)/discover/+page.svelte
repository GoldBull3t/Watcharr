<script lang="ts">
	import Spinner from "@/lib/Spinner.svelte";
	import { req, updateUserSetting } from "@/lib/util/api";
	import { store } from "@/store.svelte";
	import Poster from "@/lib/poster/Poster.svelte";
	import Icon from "@/lib/Icon.svelte";
	import MediaTypeFilter from "@/lib/search/MediaTypeFilter.svelte";
	import infScroll from "@/lib/util/infScroll";
	import paginatedLoader, {
		PaginatedLoaderRunFnAction,
	} from "@/lib/util/paginatedLoader.svelte";
	import {
		DiscoverFilter,
		MediaTypeE,
		SearchType,
		type DiscoverRequest,
		type Media,
		type PaginationResponse,
	} from "@/types";
	import { page } from "$app/state";
	import { afterNavigate, goto } from "$app/navigation";
	import { resolve } from "$app/paths";
	import { onDestroy, onMount } from "svelte";
	import PosterList from "@/lib/poster/PosterList.svelte";
	import Error from "@/lib/Error.svelte";
	import PersonPoster from "@/lib/poster/PersonPoster.svelte";
	import FilterDropDown from "./FilterDropDown.svelte";
	import PosterGridSkeleton from "@/lib/dashboard/PosterGridSkeleton.svelte";
	import { t } from "@/lib/i18n";

	const scroll = infScroll({ callback: onScrollToBottom });
	const dataLoader = paginatedLoader<Media, undefined>(load);

	let discoverFilter: DiscoverFilter = $state(DiscoverFilter.trending);
	let hideInLibrary = $state(false);
	let selectedGenre = $state("");
	let selectedYear = $state("");
	let selectedMinRating = $state(0);
	let myServicesOnly = $state(false);
	let selectedProviderIds = $derived.by<string[]>(() => {
		const raw = store.userSettings?.streamingProviders;
		if (raw) {
			try {
				return JSON.parse(raw);
			} catch {}
		}
		if (typeof localStorage !== "undefined") {
			try {
				const ls = localStorage.getItem("watcharr_my_providers");
				if (ls) return JSON.parse(ls);
			} catch {}
		}
		return ["8", "9", "337"];
	});

	const streamingProviders = [
		{ id: "8", name: "Netflix" },
		{ id: "9", name: "Prime Video" },
		{ id: "337", name: "Disney+" },
		{ id: "1899", name: "Max" },
		{ id: "350", name: "Apple TV+" },
		{ id: "283", name: "Crunchyroll" },
	];

	function toggleProvider(id: string) {
		const next = selectedProviderIds.includes(id)
			? selectedProviderIds.filter((p) => p !== id)
			: [...selectedProviderIds, id];
		const serialized = JSON.stringify(next);
		if (typeof localStorage !== "undefined") {
			localStorage.setItem("watcharr_my_providers", serialized);
		}
		if (store.userSettings) {
			updateUserSetting("streamingProviders", serialized);
		}
		if (myServicesOnly) {
			dataLoader.runFn(PaginatedLoaderRunFnAction.Reset);
		}
	}

	const movieGenres = [
		{ id: "28", label: "Action" },
		{ id: "12", label: "Adventure" },
		{ id: "16", label: "Animation" },
		{ id: "35", label: "Comedy" },
		{ id: "80", label: "Crime" },
		{ id: "99", label: "Documentary" },
		{ id: "18", label: "Drama" },
		{ id: "14", label: "Fantasy" },
		{ id: "27", label: "Horror" },
		{ id: "9648", label: "Mystery" },
		{ id: "878", label: "Sci-Fi" },
		{ id: "53", label: "Thriller" },
	];

	const tvGenres = [
		{ id: "10759", label: "Action & Adventure" },
		{ id: "16", label: "Animation" },
		{ id: "35", label: "Comedy" },
		{ id: "80", label: "Crime" },
		{ id: "99", label: "Documentary" },
		{ id: "18", label: "Drama" },
		{ id: "9648", label: "Mystery" },
		{ id: "10765", label: "Sci-Fi & Fantasy" },
	];

	const yearOptions = [
		"2026",
		"2025",
		"2024",
		"2020s",
		"2010s",
		"2000s",
		"1990s",
		"classic",
	];

	const matureCerts = new Set([
		"R",
		"NC-17",
		"TV-MA",
		"18",
		"M/18",
		"Adults Only",
		"X",
	]);

	let filteredDiscoverData = $derived.by(() => {
		let list = dataLoader.state.data ?? [];
		if (hideInLibrary) {
			list = list.filter((w) => !w.watched);
		}
		if (store.familyMode) {
			list = list.filter(
				(w) =>
					!w.certification || !matureCerts.has(w.certification.toUpperCase()),
			);
		}
		return list;
	});

	function applySeasonalPreset(
		preset: "all" | "horror" | "classics" | "anim" | "scifi",
	) {
		if (preset === "all") {
			resetAdvancedFilters();
			return;
		}
		selectedGenre = "";
		selectedYear = "";
		if (preset === "horror") {
			selectedGenre = discoverType === SearchType.show ? "9648" : "27";
		} else if (preset === "classics") {
			selectedYear = "classic";
		} else if (preset === "anim") {
			selectedGenre = "16";
		} else if (preset === "scifi") {
			selectedGenre = discoverType === SearchType.show ? "10765" : "878";
		}
		dataLoader.runFn(PaginatedLoaderRunFnAction.Reset);
	}
	let discoverType: SearchType | undefined = $derived.by(() => {
		const t = page.url.searchParams.get("type");
		if (t) {
			return t as SearchType;
		}
		return SearchType.multi;
	});
	let supportsAdvancedFilters = $derived(
		discoverType === SearchType.movie || discoverType === SearchType.show,
	);
	let activeGenres = $derived(
		discoverType === SearchType.show ? tvGenres : movieGenres,
	);
	let hasCustomFilters = $derived(
		Boolean(
			selectedGenre || selectedYear || selectedMinRating > 0 || myServicesOnly,
		),
	);
	let nextLoadParams: DiscoverRequest = $derived({
		page: dataLoader.state.page + 1,
		type: discoverType,
		filter: discoverFilter,
		genre: supportsAdvancedFilters && selectedGenre ? selectedGenre : undefined,
		year: supportsAdvancedFilters && selectedYear ? selectedYear : undefined,
		minRating:
			supportsAdvancedFilters && selectedMinRating > 0
				? selectedMinRating
				: undefined,
		watchProviders:
			supportsAdvancedFilters &&
			myServicesOnly &&
			selectedProviderIds.length > 0
				? selectedProviderIds.join("|")
				: undefined,
	});

	function resetAdvancedFilters() {
		selectedGenre = "";
		selectedYear = "";
		selectedMinRating = 0;
		myServicesOnly = false;
		dataLoader.runFn(PaginatedLoaderRunFnAction.Reset);
	}

	async function load(signal: AbortSignal) {
		console.debug("load: loadParams:", nextLoadParams);
		if (nextLoadParams.page === dataLoader.state.page) {
			console.warn("load: Already on this page, not loading it again!");
			return;
		}
		const r = await req.get<PaginationResponse<Media, undefined>>(`/discover`, {
			params: nextLoadParams,
			signal,
		});
		scroll.dataLoaded();
		return r;
	}

	async function onScrollToBottom() {
		// If an error is being shown, no more infinite scroll.
		if (dataLoader.state.reqLoadError) {
			return;
		}
		dataLoader.runFn();
	}

	function setActiveDiscoverType(to: SearchType | undefined) {
		console.debug("setActiveDiscoverType: to:", to);
		const curLocation = new URL(page.url);
		if (!to || discoverType === to) {
			curLocation.searchParams.delete("type");
		} else {
			curLocation.searchParams.set("type", to);
		}
		// Running the goto will cause afterNavigate hook to be called,
		// which will run a fresh search, so nothing else to do here.
		goto(resolve(`/discover?${curLocation.searchParams.toString()}`));
	}

	onMount(() => {
		dataLoader.runFn(PaginatedLoaderRunFnAction.Reset);
	});

	afterNavigate(() => {
		console.log(
			"afterNavigate: Query changed, performing request.",
			"searchParams:",
			page.url.searchParams,
		);
		dataLoader.abortReq("navigated away");
		dataLoader.runFn(PaginatedLoaderRunFnAction.Reset);
	});

	onDestroy(() => {
		console.debug("DISCOVER PAGE DESTROYED");
		scroll.destroy();
		dataLoader.abortReq("page destroyed");
	});
</script>

<svelte:head>
	<title>{t("discover.page_title")}</title>
</svelte:head>

<div class="content">
	<div class="inner">
		<div class="discover-header">
			<div class="header-titles">
				<h1 class="discover-title">
					<Icon i="compass" wh={28} />
					{t("discover.title")}
				</h1>
				<p class="discover-subtitle">
					{t("discover.subtitle")}
				</p>
			</div>

			<div class="discover-toolbar">
				<div class="toolbar-typefilter">
					<MediaTypeFilter
						active={discoverType}
						disabled={false}
						onChange={(nowActive) => {
							discoverFilter = DiscoverFilter.trending;
							selectedGenre = "";
							setActiveDiscoverType(nowActive as SearchType | undefined);
						}}
					/>
				</div>
				<div class="toolbar-filterdropdown">
					{#if discoverType !== SearchType.person}
						<button
							type="button"
							class="plain hide-library-toggle"
							class:active={hideInLibrary}
							onclick={() => (hideInLibrary = !hideInLibrary)}
							aria-pressed={hideInLibrary}
						>
							<Icon i={hideInLibrary ? "check" : "eye-closed"} wh={14} />
							<span>{t("discover.hide_in_library")}</span>
						</button>
					{/if}
					<FilterDropDown
						{discoverType}
						bind:active={discoverFilter}
						onChange={() => {
							dataLoader.runFn(PaginatedLoaderRunFnAction.Reset);
						}}
					/>
				</div>
			</div>

			{#if supportsAdvancedFilters}
				<div class="discover-subfilters">
					<select
						class="subfilter-select"
						aria-label={t("discover.genre_all")}
						bind:value={selectedGenre}
						onchange={() => dataLoader.runFn(PaginatedLoaderRunFnAction.Reset)}
					>
						<option value="">{t("discover.genre_all")}</option>
						{#each activeGenres as g (g.id)}
							<option value={g.id}>{g.label}</option>
						{/each}
					</select>

					<select
						class="subfilter-select"
						aria-label={t("discover.year_all")}
						bind:value={selectedYear}
						onchange={() => dataLoader.runFn(PaginatedLoaderRunFnAction.Reset)}
					>
						<option value="">{t("discover.year_all")}</option>
						{#each yearOptions as yr (yr)}
							<option value={yr}>{yr === "classic" ? "< 1990" : yr}</option>
						{/each}
					</select>

					<select
						class="subfilter-select"
						aria-label={t("discover.rating_all")}
						bind:value={selectedMinRating}
						onchange={() => dataLoader.runFn(PaginatedLoaderRunFnAction.Reset)}
					>
						<option value={0}>{t("discover.rating_all")}</option>
						<option value={6}
							>{t("discover.rating_min", { rating: "6.0" })}</option
						>
						<option value={7}
							>{t("discover.rating_min", { rating: "7.0" })}</option
						>
						<option value={8}
							>{t("discover.rating_min", { rating: "8.0" })}</option
						>
					</select>

					<button
						type="button"
						class="plain hide-library-toggle"
						class:active={myServicesOnly}
						onclick={() => {
							myServicesOnly = !myServicesOnly;
							dataLoader.runFn(PaginatedLoaderRunFnAction.Reset);
						}}
						aria-pressed={myServicesOnly}
					>
						<Icon i={myServicesOnly ? "check" : "tv"} wh={13} />
						<span>{t("discover.my_services")}</span>
					</button>

					{#if hasCustomFilters}
						<button
							type="button"
							class="plain reset-filters-btn"
							onclick={resetAdvancedFilters}
						>
							<Icon i="close" wh={13} />
							<span>{t("discover.reset_filters")}</span>
						</button>
					{/if}
				</div>
				{#if myServicesOnly}
					<div class="provider-chips-row">
						{#each streamingProviders as prov (prov.id)}
							<button
								type="button"
								class="provider-chip"
								class:active={selectedProviderIds.includes(prov.id)}
								onclick={() => toggleProvider(prov.id)}
							>
								{prov.name}
							</button>
						{/each}
					</div>
				{/if}

				<div class="provider-chips-row seasonal-row">
					<button
						type="button"
						class="provider-chip"
						class:active={!selectedGenre && !selectedYear}
						onclick={() => applySeasonalPreset("all")}
					>
						{t("discover.seasonal_all")}
					</button>
					<button
						type="button"
						class="provider-chip"
						class:active={selectedGenre === "27" || selectedGenre === "9648"}
						onclick={() => applySeasonalPreset("horror")}
					>
						🎃 {t("discover.seasonal_horror")}
					</button>
					<button
						type="button"
						class="provider-chip"
						class:active={selectedYear === "classic"}
						onclick={() => applySeasonalPreset("classics")}
					>
						🎞️ {t("discover.seasonal_classics")}
					</button>
					<button
						type="button"
						class="provider-chip"
						class:active={selectedGenre === "16"}
						onclick={() => applySeasonalPreset("anim")}
					>
						✨ {t("discover.seasonal_short_anim")}
					</button>
					<button
						type="button"
						class="provider-chip"
						class:active={selectedGenre === "878" || selectedGenre === "10765"}
						onclick={() => applySeasonalPreset("scifi")}
					>
						🚀 {t("discover.seasonal_scifi")}
					</button>
				</div>
			{/if}
		</div>

		{#if dataLoader.state.reqLoading && (!dataLoader.state.data || dataLoader.state.data.length === 0)}
			<PosterGridSkeleton count={18} />
		{:else}
			<PosterList>
				{#if filteredDiscoverData.length > 0}
					{#each filteredDiscoverData as w, i (`${i}-${w.type}-${w.ids?.tmdb || w.ids?.igdb || i}`)}
						{#if w.type === MediaTypeE.tmdbPerson}
							<PersonPoster
								id={w.ids.tmdb}
								name={w.name}
								path={w.extPosterPath}
							/>
						{:else if w.type === MediaTypeE.tmdbMovie || w.type === MediaTypeE.tmdbShow || w.type === MediaTypeE.igdbGame}
							<Poster media={w} bind:watched={w.watched} fluidSize />
						{/if}
					{/each}
				{:else if !dataLoader.state.reqLoading && !dataLoader.state.reqLoadError}
					<div class="empty-discover">
						<div class="empty-icon-wrap">
							<Icon i="compass" wh={48} />
						</div>
						<h3 class="norm">{t("discover.empty_title")}</h3>
						<p class="empty-hint">
							{t("discover.empty_hint")}
						</p>
					</div>
				{/if}
			</PosterList>
		{/if}

		{#if dataLoader.state.reqLoading && dataLoader.state.data?.length > 0}
			<div class="loader-wrap">
				<Spinner />
			</div>
		{/if}

		{#if dataLoader.state.reqLoadError}
			<div class="error-wrap">
				<Error
					pretty={t("discover.load_error")}
					error={dataLoader.state.reqLoadError}
					onRetry={() => {
						dataLoader.state.reqLoadError = undefined;
						dataLoader.runFn(PaginatedLoaderRunFnAction.ResetIfOnFirstOrNoPage);
					}}
				/>
			</div>
		{/if}
	</div>
</div>

<style lang="scss">
	.content {
		display: flex;
		width: 100%;
		justify-content: center;
		padding: 24px 20px 80px 20px;

		.inner {
			width: 100%;
			max-width: 1400px;
		}
	}

	.discover-header {
		display: flex;
		flex-direction: column;
		gap: 16px;
		margin-bottom: 24px;
		padding-bottom: 20px;
		border-bottom: 1px solid rgba(255, 255, 255, 0.06);

		.header-titles {
			display: flex;
			flex-direction: column;
			gap: 4px;

			.discover-title {
				display: flex;
				align-items: center;
				gap: 10px;
				font-size: 26px;
				font-weight: 700;
				letter-spacing: -0.02em;
				color: $text-color;
				margin: 0;
			}

			.discover-subtitle {
				font-size: 14px;
				color: $text-muted;
				margin: 0;
			}
		}

		.discover-toolbar {
			display: flex;
			flex-flow: row wrap;
			align-items: center;
			justify-content: space-between;
			gap: 12px;

			.toolbar-typefilter {
				display: flex;
				align-items: center;
			}

			.toolbar-filterdropdown {
				margin-left: auto;
				display: flex;
				align-items: center;
				gap: 10px;
			}

			.hide-library-toggle {
				display: inline-flex;
				align-items: center;
				gap: 6px;
				padding: 7px 12px;
				font-size: 13px;
				font-weight: 600;
				color: $text-muted;
				background: rgba(255, 255, 255, 0.04);
				border: 1px solid rgba(255, 255, 255, 0.1);
				border-radius: 8px;
				cursor: pointer;
				white-space: nowrap;
				transition:
					background-color 0.15s ease,
					border-color 0.15s ease,
					color 0.15s ease;

				&:hover {
					color: $text-color;
					background: rgba(255, 255, 255, 0.08);
				}

				&.active {
					color: #fbbf24;
					background: rgba(245, 158, 11, 0.14);
					border-color: rgba(245, 158, 11, 0.4);
				}
			}
		}

		@media screen and (max-width: 768px) {
			.discover-toolbar {
				flex-direction: column;
				align-items: stretch;

				.toolbar-filterdropdown {
					margin-left: 0;
					width: 100%;
				}
			}
		}
	}

	.empty-discover {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		padding: 60px 20px;
		text-align: center;
		grid-column: 1 / -1;

		.empty-icon-wrap {
			display: flex;
			align-items: center;
			justify-content: center;
			width: 80px;
			height: 80px;
			border-radius: 50%;
			background: rgba(255, 255, 255, 0.04);
			border: 1px solid rgba(255, 255, 255, 0.08);
			color: $text-muted;
			margin-bottom: 16px;
		}

		h3 {
			font-size: 20px;
			font-weight: 600;
			margin: 0 0 6px 0;
			color: $text-color;
		}

		.empty-hint {
			font-size: 14px;
			color: $text-muted;
			max-width: 360px;
			margin: 0;
		}
	}

	.loader-wrap,
	.error-wrap {
		display: flex;
		justify-content: center;
		margin: 40px 0 60px 0;
	}

	.discover-subfilters {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 10px;
		padding-top: 4px;
	}

	.subfilter-select {
		appearance: auto;
		background: $input-bg;
		color: $text-color;
		border: 1px solid $input-border;
		border-radius: $radius-sm;
		padding: 6px 10px;
		font-size: 13px;
		font-weight: 500;
		cursor: pointer;
		transition: border-color $transition-fast;

		&:hover,
		&:focus-visible {
			border-color: $brand-color;
			outline: none;
		}
	}

	.reset-filters-btn {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		padding: 6px 10px;
		font-size: 12px;
		font-weight: 500;
		color: $text-muted;
		border: 1px solid $card-border;
		border-radius: $radius-sm;
		transition:
			color $transition-fast,
			border-color $transition-fast;

		&:hover {
			color: $text-color;
			border-color: $brand-color;
		}
	}

	.provider-chips-row {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		padding-top: 4px;
	}

	.provider-chip {
		padding: 5px 10px;
		font-size: 12px;
		font-weight: 500;
		border-radius: $radius-full;
		border: 1px solid $card-border;
		background: $accent-color;
		color: $text-muted;
		cursor: pointer;
		transition:
			border-color $transition-fast,
			color $transition-fast,
			background-color $transition-fast;

		&:hover {
			color: $text-color;
			border-color: $brand-color;
		}

		&.active {
			background: $brand-color;
			border-color: $brand-color;
			color: #0b0e14;
			font-weight: 600;
		}
	}
</style>
