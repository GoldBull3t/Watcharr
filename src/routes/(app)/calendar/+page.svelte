<script lang="ts">
	import { resolve } from "$app/paths";
	import { SvelteDate } from "svelte/reactivity";
	import Icon from "@/lib/Icon.svelte";
	import Error from "@/lib/Error.svelte";
	import SpinnerTiny from "@/lib/SpinnerTiny.svelte";
	import { req, updateUserSetting } from "@/lib/util/api";
	import { notify } from "@/lib/util/notify";
	import { store } from "@/store.svelte";
	import type {
		CalendarEvent,
		CalendarFilter,
		CalendarType,
		Media,
	} from "@/types";
	import CalendarWebhookModal from "@/lib/calendar/CalendarWebhookModal.svelte";
	import CalendarDayModal from "@/lib/calendar/CalendarDayModal.svelte";
	import CalendarSubscribeModal from "@/lib/calendar/CalendarSubscribeModal.svelte";
	import { downloadIcsFile } from "@/lib/calendar/icsExport";
	import RelativeDateBadge from "@/lib/content/RelativeDateBadge.svelte";
	import { t, i18n } from "@/lib/i18n";

	let dateLocale = $derived(i18n.currentLocale === "pt" ? "pt-PT" : "en-US");

	type CalendarViewMode = "month" | "week" | "wall" | "agenda";

	let viewMode: CalendarViewMode = $state(
		(store.userSettings?.calendarView as CalendarViewMode) ||
			(typeof localStorage !== "undefined" &&
				(localStorage.getItem("watcharr_calendar_view") as CalendarViewMode)) ||
			"month",
	);

	function setViewMode(mode: CalendarViewMode) {
		viewMode = mode;
		if (typeof localStorage !== "undefined") {
			localStorage.setItem("watcharr_calendar_view", mode);
		}
		if (store.userSettings) {
			updateUserSetting("calendarView", mode, undefined, true);
		}
	}

	let scopeFilter: CalendarFilter = $state("library");
	let typeFilter: CalendarType = $state("all");
	let webhookModalOpen: boolean = $state(false);
	let subscribeModalOpen: boolean = $state(false);
	let filtersOpen: boolean = $state(false);
	let actionsMenuOpen: boolean = $state(false);

	let activeFilterCount = $derived.by(() => {
		let count = 0;
		if (scopeFilter !== "library") count++;
		if (typeFilter !== "all") count++;
		if (activeStatuses.size > 0) count++;
		if (hideWatched) count++;
		if (hideSpoilers) count++;
		return count;
	});

	// Multi-status filter ("ALL" or comma-separated statuses: WATCHING, PLANNED, HOLD)
	let statusFilterStr: string = $state(
		store.userSettings?.calendarStatuses ||
			(typeof localStorage !== "undefined" &&
			localStorage.getItem("watcharr_calendar_active_only") === "true"
				? "WATCHING"
				: "ALL"),
	);

	let activeStatuses = $derived.by(() => {
		if (!statusFilterStr || statusFilterStr === "ALL") return new Set<string>();
		return new Set(
			statusFilterStr
				.split(",")
				.map((s) => s.trim().toUpperCase())
				.filter(Boolean),
		);
	});

	function setStatusFilter(status: "ALL" | "WATCHING" | "PLANNED" | "HOLD") {
		if (status === "ALL") {
			statusFilterStr = "ALL";
		} else {
			const next = new Set(activeStatuses);
			if (next.has(status)) {
				next.delete(status);
			} else {
				next.add(status);
			}
			statusFilterStr = next.size === 0 ? "ALL" : Array.from(next).join(",");
			if (scopeFilter !== "library") {
				scopeFilter = "library";
			}
		}
		if (typeof localStorage !== "undefined") {
			localStorage.setItem(
				"watcharr_calendar_active_only",
				statusFilterStr === "WATCHING" ? "true" : "false",
			);
		}
		if (store.userSettings) {
			updateUserSetting("calendarStatuses", statusFilterStr, undefined, true);
		}
	}

	let hideWatched: boolean = $state(
		Boolean(store.userSettings?.calendarHideWatched),
	);

	function toggleHideWatched() {
		hideWatched = !hideWatched;
		if (store.userSettings) {
			updateUserSetting("calendarHideWatched", hideWatched, undefined, true);
		}
	}

	// Current reference date (defaults to today)
	const currentDate = new SvelteDate();

	let events: CalendarEvent[] = $state([]);
	let loading: boolean = $state(true);
	let error: unknown | undefined = $state();

	// State for day releases modal when day has multiple releases
	let activeDayModalDate: string | undefined = $state();
	let activeDayModalEvents: CalendarEvent[] = $state([]);
	let markingEpisodeIds: Record<string, boolean> = $state({});
	let watchedEpisodeIds: Record<string, boolean> = $state({});
	let hideSpoilers = $state(Boolean(store.userSettings?.hideSpoilers));

	function toggleHideSpoilers() {
		hideSpoilers = !hideSpoilers;
		if (store.userSettings) {
			updateUserSetting("hideSpoilers", hideSpoilers, undefined, true);
		}
	}

	let settingsSynced = false;
	$effect(() => {
		const s = store.userSettings;
		if (!s || settingsSynced) return;
		settingsSynced = true;
		if (s.calendarView) viewMode = s.calendarView as CalendarViewMode;
		if (s.calendarStatuses) statusFilterStr = s.calendarStatuses;
		if (s.calendarHideWatched !== undefined)
			hideWatched = Boolean(s.calendarHideWatched);
		if (s.hideSpoilers !== undefined) hideSpoilers = Boolean(s.hideSpoilers);
	});
	const todayIsoStr = formatLocalDate(new Date());

	async function markCalendarEpisodeWatched(ev: CalendarEvent, e: MouseEvent) {
		e.preventDefault();
		e.stopPropagation();
		if (
			ev.mediaType !== "tv" ||
			!ev.episodeNumber ||
			markingEpisodeIds[ev.id] ||
			watchedEpisodeIds[ev.id]
		) {
			return;
		}
		markingEpisodeIds = { ...markingEpisodeIds, [ev.id]: true };
		try {
			const showData = await req.get<Media>(`/content/tv/${ev.mediaId}`);
			const watchedId = showData?.watched?.id;
			if (!watchedId) {
				notify({ type: "error", text: t("upnext.mark_failed") });
				return;
			}
			await req.post("/watched/episode", {
				watchedId,
				seasonNumber: ev.seasonNumber ?? 1,
				episodeNumber: ev.episodeNumber,
				status: "FINISHED",
			});
			watchedEpisodeIds = { ...watchedEpisodeIds, [ev.id]: true };
			notify({ type: "success", text: t("calendar.watched_done") });
		} catch (err) {
			console.error("Calendar: Failed to mark episode watched:", err);
			notify({ type: "error", text: t("upnext.mark_failed") });
		} finally {
			const next = { ...markingEpisodeIds };
			delete next[ev.id];
			markingEpisodeIds = next;
		}
	}

	function handleExportIcs() {
		if (!displayedEvents || displayedEvents.length === 0) {
			notify({ type: "error", text: t("calendar.export_ics_empty") });
			return;
		}
		downloadIcsFile(displayedEvents);
		notify({ type: "success", text: t("calendar.export_ics_done") });
	}

	async function handleCopyIcsFeedUrl() {
		try {
			const res = await req.get<{ apiKey: string }>("/user/api-key");
			if (!res?.apiKey) {
				notify({ type: "error", text: t("addon.load_key_error") });
				return;
			}
			const url = `${window.location.origin}/api/calendar/ics?token=${res.apiKey}`;
			await navigator.clipboard.writeText(url);
			notify({ type: "success", text: t("calendar.subscribe_ics_copied") });
		} catch {
			notify({ type: "error", text: t("addon.load_key_error") });
		}
	}

	function openDayModal(dateStr: string, eventsList: CalendarEvent[]) {
		activeDayModalDate = dateStr;
		activeDayModalEvents = eventsList;
	}

	function closeDayModal() {
		activeDayModalDate = undefined;
		activeDayModalEvents = [];
	}

	// Helper to format local date YYYY-MM-DD
	function formatLocalDate(d: Date | SvelteDate): string {
		const year = d.getFullYear();
		const month = String(d.getMonth() + 1).padStart(2, "0");
		const day = String(d.getDate()).padStart(2, "0");
		return `${year}-${month}-${day}`;
	}

	// Compute date range for current view and date
	const dateRange = $derived.by(() => {
		const y = currentDate.getFullYear();
		const m = currentDate.getMonth();

		if (viewMode === "month" || viewMode === "wall") {
			// Month start and end
			const firstDayOfMonth = new SvelteDate(y, m, 1);
			const lastDayOfMonth = new SvelteDate(y, m + 1, 0);

			// Pad with days from previous month to start on Monday
			const dayOfWeek = (firstDayOfMonth.getDay() + 6) % 7;
			const startDate = new SvelteDate(firstDayOfMonth);
			startDate.setDate(startDate.getDate() - dayOfWeek);

			// Pad with days from next month to complete weeks
			const endDate = new SvelteDate(lastDayOfMonth);
			const trailingDays =
				(7 - ((lastDayOfMonth.getDay() + 6) % 7) - 1 + 7) % 7;
			endDate.setDate(endDate.getDate() + trailingDays);

			return {
				start: formatLocalDate(startDate),
				end: formatLocalDate(endDate),
				title: firstDayOfMonth.toLocaleString(dateLocale, {
					month: "long",
					year: "numeric",
				}),
			};
		} else if (viewMode === "week") {
			// Monday to Sunday of the current week
			const dayOfWeek = (currentDate.getDay() + 6) % 7;
			const startDate = new SvelteDate(currentDate);
			startDate.setDate(startDate.getDate() - dayOfWeek);

			const endDate = new SvelteDate(startDate);
			endDate.setDate(endDate.getDate() + 6);

			const titleStart = startDate.toLocaleString(dateLocale, {
				month: "short",
				day: "numeric",
			});
			const titleEnd = endDate.toLocaleString(dateLocale, {
				month: "short",
				day: "numeric",
				year: "numeric",
			});

			return {
				start: formatLocalDate(startDate),
				end: formatLocalDate(endDate),
				title: `${titleStart} – ${titleEnd}`,
			};
		} else {
			// Agenda: 30 days ahead from currentDate
			const startDate = new SvelteDate(currentDate);
			const endDate = new SvelteDate(currentDate);
			endDate.setDate(endDate.getDate() + 30);

			return {
				start: formatLocalDate(startDate),
				end: formatLocalDate(endDate),
				title: `${startDate.toLocaleString(dateLocale, { month: "short", day: "numeric" })} + 30 days`,
			};
		}
	});

	// Fetch calendar events whenever parameters change
	let lastReqKey = "";
	$effect(() => {
		const { start, end } = dateRange;
		const region = store.userSettings?.country || "";
		const curScope = scopeFilter;
		const curType = typeFilter;

		// When filtering by library, region does not alter results.
		// Ignore region changes in library mode to avoid duplicate requests when user settings resolve.
		const reqKey = `${start}:${end}:${curScope}:${curType}:${curScope === "library" ? "" : region}`;
		if (reqKey === lastReqKey) {
			return;
		}
		lastReqKey = reqKey;

		const controller = new AbortController();
		loading = true;
		error = undefined;

		req
			.get<CalendarEvent[]>("/calendar", {
				params: {
					start,
					end,
					filter: curScope,
					type: curType,
					region: curScope === "library" ? "" : region,
				},
				signal: controller.signal,
			})
			.then((res) => {
				if (!controller.signal.aborted) {
					events = Array.isArray(res) ? res : [];
				}
			})
			.catch((err) => {
				if (controller.signal.aborted) return;
				console.error("Calendar: Failed to load events:", err);
				error = err;
				events = [];
			})
			.finally(() => {
				if (!controller.signal.aborted) {
					loading = false;
				}
			});

		return () => {
			controller.abort();
		};
	});

	// Period navigation
	function prevPeriod() {
		if (viewMode === "month" || viewMode === "wall") {
			currentDate.setDate(1);
			currentDate.setMonth(currentDate.getMonth() - 1);
		} else if (viewMode === "week") {
			currentDate.setDate(currentDate.getDate() - 7);
		} else {
			currentDate.setDate(currentDate.getDate() - 30);
		}
	}

	function nextPeriod() {
		if (viewMode === "month" || viewMode === "wall") {
			currentDate.setDate(1);
			currentDate.setMonth(currentDate.getMonth() + 1);
		} else if (viewMode === "week") {
			currentDate.setDate(currentDate.getDate() + 7);
		} else {
			currentDate.setDate(currentDate.getDate() + 30);
		}
	}

	function jumpToday() {
		currentDate.setTime(Date.now());
	}

	// Month grid days computation
	const monthDays = $derived.by(() => {
		if (viewMode !== "month") return [];
		const y = currentDate.getFullYear();
		const m = currentDate.getMonth();

		const firstDayOfMonth = new SvelteDate(y, m, 1);
		const dayOfWeek = (firstDayOfMonth.getDay() + 6) % 7;

		const start = new SvelteDate(firstDayOfMonth);
		start.setDate(start.getDate() - dayOfWeek);

		const days: {
			date: SvelteDate;
			dateStr: string;
			isCurrentMonth: boolean;
			isToday: boolean;
		}[] = [];
		const todayStr = formatLocalDate(new SvelteDate());

		// 6 weeks * 7 days = 42 cells grid
		for (let i = 0; i < 42; i++) {
			const d = new SvelteDate(start);
			d.setDate(d.getDate() + i);
			const dateStr = formatLocalDate(d);

			days.push({
				date: d,
				dateStr,
				isCurrentMonth: d.getMonth() === m,
				isToday: dateStr === todayStr,
			});
		}

		return days;
	});

	// Week days computation
	const weekDays = $derived.by(() => {
		if (viewMode !== "week") return [];
		const dayOfWeek = (currentDate.getDay() + 6) % 7;
		const start = new SvelteDate(currentDate);
		start.setDate(start.getDate() - dayOfWeek);

		const todayStr = formatLocalDate(new SvelteDate());
		const days: { date: SvelteDate; dateStr: string; isToday: boolean }[] = [];

		for (let i = 0; i < 7; i++) {
			const d = new SvelteDate(start);
			d.setDate(d.getDate() + i);
			const dateStr = formatLocalDate(d);
			days.push({
				date: d,
				dateStr,
				isToday: dateStr === todayStr,
			});
		}

		return days;
	});

	function isEventWatched(ev: CalendarEvent): boolean {
		return Boolean(ev.watched || watchedEpisodeIds[ev.id]);
	}

	function isSpoilerMasked(ev: CalendarEvent): boolean {
		return hideSpoilers && !isEventWatched(ev) && ev.mediaType === "tv";
	}

	let statusCounts = $derived.by(() => {
		const counts = { WATCHING: 0, PLANNED: 0, HOLD: 0 };
		for (const ev of events) {
			const st = ev.status?.toUpperCase();
			if (st === "WATCHING") counts.WATCHING++;
			else if (st === "PLANNED") counts.PLANNED++;
			else if (st === "HOLD") counts.HOLD++;
		}
		return counts;
	});

	// Filter events based on selected statuses & hideWatched toggle
	const displayedEvents = $derived.by(() => {
		return events.filter((ev) => {
			if (hideWatched && isEventWatched(ev)) return false;
			if (activeStatuses.size > 0) {
				const st = ev.status?.toUpperCase() ?? "";
				if (!activeStatuses.has(st)) return false;
			}
			return true;
		});
	});

	// Upcoming highlights ("Today & Up Next", next 7 days)
	const upcomingHighlights = $derived.by(() => {
		const today = new Date(todayIsoStr + "T00:00:00");
		const maxDate = new Date(today);
		maxDate.setDate(maxDate.getDate() + 7);
		const maxIso = formatLocalDate(maxDate);

		return displayedEvents
			.filter((ev) => ev.releaseDate >= todayIsoStr && ev.releaseDate <= maxIso)
			.slice(0, 10)
			.map((ev) => {
				const evDate = new Date(ev.releaseDate + "T00:00:00");
				const diffDays = Math.round(
					(evDate.getTime() - today.getTime()) / (1000 * 60 * 60 * 24),
				);
				return {
					ev,
					diffDays,
					countdownLabel:
						diffDays === 0
							? t("calendar.today")
							: diffDays === 1
								? t("calendar.upcoming_tomorrow")
								: t("calendar.upcoming_in_days").replace(
										"{days}",
										String(diffDays),
									),
				};
			});
	});

	// Group events by date string
	const eventsByDate = $derived.by(() => {
		const map: Record<string, CalendarEvent[]> = {};
		for (const ev of displayedEvents) {
			if (!ev.releaseDate) continue;
			if (!map[ev.releaseDate]) {
				map[ev.releaseDate] = [];
			}
			map[ev.releaseDate].push(ev);
		}
		return map;
	});

	// Unique dates for Agenda view, grouped into Today / Tomorrow / This Week / Later
	const agendaDates = $derived.by(() => {
		if (viewMode !== "agenda") return [];
		const dates = Object.keys(eventsByDate).sort();
		return dates.map((dateStr) => ({
			dateStr,
			date: new SvelteDate(dateStr + "T00:00:00"),
			events: eventsByDate[dateStr] || [],
		}));
	});

	const agendaSections = $derived.by(() => {
		if (viewMode !== "agenda") return [];
		const today = new Date(todayIsoStr + "T00:00:00");
		const buckets: Record<
			"today" | "tomorrow" | "this_week" | "later",
			typeof agendaDates
		> = {
			today: [],
			tomorrow: [],
			this_week: [],
			later: [],
		};
		for (const group of agendaDates) {
			const diff = Math.round(
				(group.date.getTime() - today.getTime()) / (1000 * 60 * 60 * 24),
			);
			if (diff === 0) buckets.today.push(group);
			else if (diff === 1) buckets.tomorrow.push(group);
			else if (diff > 1 && diff <= 7) buckets.this_week.push(group);
			else buckets.later.push(group);
		}
		const defs: {
			key: "today" | "tomorrow" | "this_week" | "later";
			label: string;
		}[] = [
			{ key: "today", label: t("calendar.group_today") },
			{ key: "tomorrow", label: t("calendar.group_tomorrow") },
			{ key: "this_week", label: t("calendar.group_this_week") },
			{ key: "later", label: t("calendar.group_later") },
		];
		return defs
			.filter((d) => buckets[d.key].length > 0)
			.map((d) => ({ ...d, groups: buckets[d.key] }));
	});

	// Grouped releases for Wall Grid view
	const wallGroups = $derived.by(() => {
		if (viewMode !== "wall") return [];
		const sortedDates = Object.keys(eventsByDate).sort();
		const todayStr = formatLocalDate(new Date());
		return sortedDates.map((dateStr) => {
			const d = new SvelteDate(dateStr + "T00:00:00");
			return {
				dateStr,
				date: d,
				isToday: dateStr === todayStr,
				events: eventsByDate[dateStr] || [],
			};
		});
	});

	function getMediaHref(
		ev: CalendarEvent,
	): `${`/${"movie" | "tv"}/${string}`}` {
		return ev.mediaType === "movie"
			? `/movie/${ev.mediaId}`
			: `/tv/${ev.mediaId}`;
	}

	function getPosterSrc(ev: CalendarEvent): string | undefined {
		return ev.posterPath
			? `https://image.tmdb.org/t/p/w200${ev.posterPath}`
			: undefined;
	}
</script>

<svelte:head>
	<title>{t("calendar.page_title")}</title>
</svelte:head>

<div class="calendar-page">
	<!-- Top Bar / Controls (Clean 1-Row Header) -->
	<header class="calendar-toolbar">
		<div class="left-controls">
			<div class="title-with-icon">
				<Icon i="calendar" wh={24} />
				<h2 class="page-title">{t("calendar.title")}</h2>
			</div>

			<div class="nav-cluster">
				<button
					type="button"
					class="plain icon-btn"
					onclick={prevPeriod}
					aria-label={t("dashboard.spotlight_prev")}
					title={t("dashboard.spotlight_prev")}
				>
					<Icon i="chevron" wh={16} facing="left" />
				</button>
				<button type="button" class="today-btn" onclick={jumpToday}>
					{t("calendar.today")}
				</button>
				<button
					type="button"
					class="plain icon-btn"
					onclick={nextPeriod}
					aria-label={t("dashboard.spotlight_next")}
					title={t("dashboard.spotlight_next")}
				>
					<Icon i="chevron" wh={16} facing="right" />
				</button>
				<h3 class="period-title">{dateRange.title}</h3>
			</div>
		</div>

		<div class="right-controls">
			<!-- Segmented View Mode: Month / Week / Agenda / Wall -->
			<div class="pill-group view-switcher">
				<button
					type="button"
					class="pill-btn"
					class:active={viewMode === "month"}
					onclick={() => setViewMode("month")}
				>
					{t("calendar.view_month")}
				</button>
				<button
					type="button"
					class="pill-btn"
					class:active={viewMode === "week"}
					onclick={() => setViewMode("week")}
				>
					{t("calendar.view_week")}
				</button>
				<button
					type="button"
					class="pill-btn"
					class:active={viewMode === "agenda"}
					onclick={() => setViewMode("agenda")}
				>
					{t("calendar.view_agenda")}
				</button>
				<button
					type="button"
					class="pill-btn"
					class:active={viewMode === "wall"}
					onclick={() => setViewMode("wall")}
				>
					{t("calendar.view_wall")}
				</button>
			</div>

			<!-- Expandable Filters Button -->
			<button
				type="button"
				class="pill-btn toolbar-action-btn"
				class:active={filtersOpen || activeFilterCount > 0}
				onclick={() => {
					filtersOpen = !filtersOpen;
					actionsMenuOpen = false;
				}}
				title={t("calendar.filters")}
			>
				<Icon i="filter" wh={15} />
				<span class="btn-label">{t("calendar.filters")}</span>
				{#if activeFilterCount > 0}
					<span class="watching-count">{activeFilterCount}</span>
				{/if}
			</button>

			<!-- Sync & Alerts Menu Dropdown -->
			<div class="actions-menu-wrap">
				<button
					type="button"
					class="pill-btn toolbar-action-btn icon-only-mobile"
					class:active={actionsMenuOpen}
					class:has-webhook={!!store.userSettings?.calendarWebhookEnabled}
					onclick={() => {
						actionsMenuOpen = !actionsMenuOpen;
					}}
					title={t("calendar.sync_alerts")}
					aria-label={t("calendar.sync_alerts")}
				>
					<Icon i="notifications" wh={15} />
					<span class="btn-label">{t("calendar.sync_alerts")}</span>
					{#if store.userSettings?.calendarWebhookEnabled}
						<span class="active-dot"></span>
					{/if}
				</button>

				{#if actionsMenuOpen}
					<div class="actions-dropdown">
						<button
							type="button"
							class="plain dropdown-item"
							onclick={() => {
								actionsMenuOpen = false;
								handleExportIcs();
							}}
						>
							<Icon i="download" wh={15} />
							<span>{t("calendar.export_ics")}</span>
						</button>
						<button
							type="button"
							class="plain dropdown-item"
							onclick={() => {
								actionsMenuOpen = false;
								subscribeModalOpen = true;
							}}
						>
							<Icon i="calendar" wh={15} />
							<span>{t("calendar.subscribe_ics")}</span>
						</button>
						<button
							type="button"
							class="plain dropdown-item"
							onclick={() => {
								actionsMenuOpen = false;
								webhookModalOpen = true;
							}}
						>
							<Icon i="notifications" wh={15} />
							<span>{t("calendar.webhook_alerts")}</span>
							{#if store.userSettings?.calendarWebhookEnabled}
								<span class="active-dot"></span>
							{/if}
						</button>
					</div>
				{/if}
			</div>
		</div>
	</header>

	<!-- Expandable Filters Drawer -->
	{#if filtersOpen}
		<section class="filters-drawer" aria-label={t("calendar.filters")}>
			<div class="drawer-group">
				<span class="drawer-label">{t("calendar.filter_scope")}</span>
				<div class="pill-group">
					<button
						type="button"
						class="pill-btn"
						class:active={scopeFilter === "library"}
						onclick={() => (scopeFilter = "library")}
					>
						{t("calendar.scope_library")}
					</button>
					<button
						type="button"
						class="pill-btn"
						class:active={scopeFilter === "all"}
						onclick={() => (scopeFilter = "all")}
					>
						{t("calendar.scope_all")}
					</button>
				</div>
			</div>

			<div class="drawer-group">
				<span class="drawer-label">{t("calendar.filter_type")}</span>
				<div class="pill-group">
					<button
						type="button"
						class="pill-btn"
						class:active={typeFilter === "all"}
						onclick={() => (typeFilter = "all")}
					>
						{t("status.all")}
					</button>
					<button
						type="button"
						class="pill-btn"
						class:active={typeFilter === "movie"}
						onclick={() => (typeFilter = "movie")}
					>
						{t("profile.movies")}
					</button>
					<button
						type="button"
						class="pill-btn"
						class:active={typeFilter === "tv"}
						onclick={() => (typeFilter = "tv")}
					>
						{t("profile.shows")}
					</button>
				</div>
			</div>

			<div class="drawer-group">
				<span class="drawer-label">{t("calendar.filter_status")}</span>
				<div class="pill-group">
					<button
						type="button"
						class="pill-btn"
						class:active={activeStatuses.size === 0}
						onclick={() => setStatusFilter("ALL")}
					>
						{t("calendar.status_all")}
					</button>
					<button
						type="button"
						class="pill-btn"
						class:active={activeStatuses.has("WATCHING")}
						onclick={() => setStatusFilter("WATCHING")}
					>
						<span>{t("calendar.status_watching")}</span>
						{#if statusCounts.WATCHING > 0}
							<span class="watching-count">{statusCounts.WATCHING}</span>
						{/if}
					</button>
					<button
						type="button"
						class="pill-btn"
						class:active={activeStatuses.has("PLANNED")}
						onclick={() => setStatusFilter("PLANNED")}
					>
						<span>{t("calendar.status_planned")}</span>
						{#if statusCounts.PLANNED > 0}
							<span class="watching-count">{statusCounts.PLANNED}</span>
						{/if}
					</button>
					<button
						type="button"
						class="pill-btn"
						class:active={activeStatuses.has("HOLD")}
						onclick={() => setStatusFilter("HOLD")}
					>
						<span>{t("calendar.status_hold")}</span>
						{#if statusCounts.HOLD > 0}
							<span class="watching-count">{statusCounts.HOLD}</span>
						{/if}
					</button>
				</div>
			</div>

			<div class="drawer-group">
				<span class="drawer-label">{t("calendar.filter_options")}</span>
				<div class="drawer-toggles">
					<button
						type="button"
						class="pill-btn"
						class:active={hideWatched}
						onclick={toggleHideWatched}
					>
						<Icon i="check" wh={14} />
						<span>{t("calendar.hide_watched")}</span>
					</button>
					<button
						type="button"
						class="pill-btn"
						class:active={hideSpoilers}
						onclick={toggleHideSpoilers}
					>
						<Icon i={hideSpoilers ? "eye-closed" : "eye"} wh={14} />
						<span>{t("calendar.hide_spoilers")}</span>
					</button>
				</div>
			</div>
		</section>
	{/if}

	<!-- Today & Up Next Countdown Strip -->
	{#if !loading && !error && upcomingHighlights.length > 0}
		<section class="upcoming-strip" aria-label={t("calendar.upcoming_title")}>
			<div class="upcoming-header">
				<Icon i="clock" wh={15} />
				<span>{t("calendar.upcoming_title")}</span>
				<span class="upcoming-count">{upcomingHighlights.length}</span>
			</div>
			<div class="upcoming-scroll small-scrollbar">
				{#each upcomingHighlights as item (item.ev.id)}
					{@const poster = getPosterSrc(item.ev)}
					{@const masked = isSpoilerMasked(item.ev)}
					{@const isMarked = isEventWatched(item.ev)}
					<a
						href={resolve(getMediaHref(item.ev))}
						class="upcoming-card"
						class:is-today={item.diffDays === 0}
						class:is-watched={isMarked}
					>
						<div class="upcoming-poster">
							{#if poster}
								<img src={poster} alt={item.ev.title} loading="lazy" />
							{:else}
								<div class="upcoming-fallback">
									<Icon
										i={item.ev.mediaType === "movie" ? "film" : "tv"}
										wh={18}
									/>
								</div>
							{/if}
						</div>
						<div class="upcoming-info">
							<div class="upcoming-badges">
								<span
									class="countdown-pill"
									class:is-today={item.diffDays === 0}
								>
									{item.countdownLabel}
								</span>
								{#if item.ev.isPremiere}
									<span class="event-kind-pill premiere">
										{item.ev.premiereType === "series"
											? t("calendar.series_premiere")
											: t("calendar.season_premiere")}
									</span>
								{:else if item.ev.isFinale}
									<span class="event-kind-pill finale">
										{t("calendar.season_finale")}
									</span>
								{/if}
							</div>
							<strong class="upcoming-title">{item.ev.title}</strong>
							<span class="upcoming-sub">
								{#if item.ev.episodeNumber}
									S{item.ev.seasonNumber}E{item.ev.episodeNumber}
									{#if item.ev.episodeName && !masked}
										· {item.ev.episodeName}
									{:else if masked}
										· {t("calendar.spoiler_hidden")}
									{/if}
								{:else}
									{item.ev.mediaType === "tv"
										? t("dashboard.type_show")
										: t("dashboard.type_movie")}
								{/if}
							</span>
						</div>
					</a>
				{/each}
			</div>
		</section>
	{/if}

	{#if error}
		<Error
			pretty="Failed to load calendar events"
			{error}
			onRetry={() => {
				lastReqKey = "";
			}}
		/>
	{:else if loading && events.length === 0}
		<div
			class="month-container skeleton-calendar"
			aria-hidden="true"
			role="status"
		>
			<div class="month-header-row">
				<div class="day-name">Mon</div>
				<div class="day-name">Tue</div>
				<div class="day-name">Wed</div>
				<div class="day-name">Thu</div>
				<div class="day-name">Fri</div>
				<div class="day-name">Sat</div>
				<div class="day-name">Sun</div>
			</div>
			<div class="month-grid">
				{#each Array.from({ length: 28 }, (__, idx) => idx) as i (i)}
					<div class="month-cell skeleton-cell">
						<div class="cell-top">
							<span class="day-num shimmer skeleton-num"></span>
						</div>
						{#if i % 3 === 0}
							<div class="skeleton-chip shimmer"></div>
						{/if}
					</div>
				{/each}
			</div>
		</div>
	{:else}
		<!-- MONTH VIEW -->
		{#if viewMode === "month"}
			<div class="month-container">
				<!-- Days of week headers -->
				<div class="month-header-row">
					<div class="day-name">Mon</div>
					<div class="day-name">Tue</div>
					<div class="day-name">Wed</div>
					<div class="day-name">Thu</div>
					<div class="day-name">Fri</div>
					<div class="day-name">Sat</div>
					<div class="day-name">Sun</div>
				</div>

				<!-- 42 day grid -->
				<div class="month-grid">
					{#each monthDays as day (day.dateStr)}
						{@const dayEvents = eventsByDate[day.dateStr] || []}
						<div
							class="month-cell"
							class:other-month={!day.isCurrentMonth}
							class:is-today={day.isToday}
							class:has-events={dayEvents.length > 0}
						>
							<div class="cell-top">
								<span class="day-number">{day.date.getDate()}</span>
								{#if dayEvents.length > 0}
									<button
										type="button"
										class="plain day-count-badge"
										onclick={() => openDayModal(day.dateStr, dayEvents)}
										title="View all {dayEvents.length} releases"
										aria-label="View all {dayEvents.length} releases for this day"
									>
										{dayEvents.length}
									</button>
								{/if}
							</div>

							<div class="cell-events small-scrollbar">
								{#each dayEvents.slice(0, dayEvents.length <= 3 ? 3 : 2) as ev (ev.id)}
									{@const isMarked = isEventWatched(ev)}
									<a
										href={resolve(getMediaHref(ev))}
										class="mini-event-chip"
										class:is-show={ev.mediaType === "tv"}
										class:is-premiere={ev.isPremiere}
										class:is-finale={ev.isFinale}
										class:is-watched={isMarked}
										title={`${ev.title}${ev.episodeNumber ? ` - S${ev.seasonNumber}E${ev.episodeNumber}` : ""}`}
									>
										<span class="chip-dot"></span>
										<span class="chip-title">
											{#if ev.episodeNumber}
												S{ev.seasonNumber}E{ev.episodeNumber} {ev.title}
											{:else}
												{ev.title}
											{/if}
										</span>
										{#if ev.isPremiere}
											<span class="chip-tag premiere">P</span>
										{:else if ev.isFinale}
											<span class="chip-tag finale">F</span>
										{/if}
									</a>
								{/each}
								{#if dayEvents.length > 3}
									<button
										type="button"
										class="plain more-events-btn"
										onclick={() => openDayModal(day.dateStr, dayEvents)}
										title="View all {dayEvents.length} releases for this day"
									>
										{t("calendar.more_count").replace(
											"{count}",
											String(dayEvents.length - 2),
										)}
									</button>
								{/if}
							</div>
						</div>
					{/each}
				</div>
			</div>

			<!-- WEEK VIEW -->
		{:else if viewMode === "week"}
			<div class="week-container">
				<div class="week-grid">
					{#each weekDays as day (day.dateStr)}
						{@const dayEvents = eventsByDate[day.dateStr] || []}
						<div class="week-col" class:is-today={day.isToday}>
							<div class="week-col-header">
								<span class="week-day-name">
									{day.date.toLocaleString(dateLocale, { weekday: "short" })}
								</span>
								<span class="week-day-number">{day.date.getDate()}</span>
							</div>

							<div class="week-col-events small-scrollbar">
								{#if dayEvents.length === 0}
									<div class="no-events-placeholder">
										<span>No releases</span>
									</div>
								{:else}
									{#each dayEvents as ev (ev.id)}
										{@const poster = getPosterSrc(ev)}
										{@const isMarked = isEventWatched(ev)}
										{@const isMarking = Boolean(markingEpisodeIds[ev.id])}
										{@const masked = isSpoilerMasked(ev)}
										<div class="week-event-card" class:is-watched={isMarked}>
											<a
												href={resolve(getMediaHref(ev))}
												class="week-card-link"
											>
												<div class="card-thumb">
													{#if poster}
														<img src={poster} alt={ev.title} loading="lazy" />
													{:else}
														<div class="fallback-icon">
															<Icon
																i={ev.mediaType === "movie" ? "film" : "tv"}
																wh={20}
															/>
														</div>
													{/if}
												</div>
												<div class="card-content">
													<strong class="event-title">{ev.title}</strong>
													<div class="week-tags-row">
														{#if ev.episodeNumber}
															<span class="ep-tag">
																S{ev.seasonNumber}·E{ev.episodeNumber}
															</span>
														{:else}
															<span class="movie-tag"
																>{t("dashboard.type_movie")}</span
															>
														{/if}
														{#if ev.isPremiere}
															<span class="event-kind-pill premiere">
																{ev.premiereType === "series"
																	? t("calendar.series_premiere")
																	: t("calendar.season_premiere")}
															</span>
														{:else if ev.isFinale}
															<span class="event-kind-pill finale">
																{t("calendar.season_finale")}
															</span>
														{/if}
													</div>
													{#if ev.episodeNumber && ev.episodeName}
														<span class="ep-name" class:spoiler-masked={masked}>
															{masked
																? t("calendar.spoiler_hidden")
																: ev.episodeName}
														</span>
													{/if}
													{#if ev.inLibrary && ev.status}
														<span class="library-tag">{ev.status}</span>
													{/if}
												</div>
											</a>
											{#if ev.mediaType === "tv" && ev.episodeNumber && ev.inLibrary}
												<button
													type="button"
													class="plain week-watch-btn"
													class:is-done={isMarked}
													disabled={isMarking || isMarked}
													onclick={(e) => markCalendarEpisodeWatched(ev, e)}
													title={t("calendar.mark_watched")}
												>
													{#if isMarking}
														<SpinnerTiny />
													{:else}
														<Icon i="check" wh={13} />
													{/if}
												</button>
											{/if}
										</div>
									{/each}
								{/if}
							</div>
						</div>
					{/each}
				</div>
			</div>

			<!-- POSTER WALL GRID VIEW -->
		{:else if viewMode === "wall"}
			<div class="wall-container">
				{#if wallGroups.length === 0}
					<div class="empty-state">
						<Icon i="film" wh={48} />
						<h3>Nenhuma estreia encontrada neste mês</h3>
						<p>
							Não foram encontrados lançamentos de filmes ou episódios para este
							período.
						</p>
						{#if scopeFilter === "library"}
							<button
								class="pill-btn primary"
								onclick={() => (scopeFilter = "all")}
							>
								Ver Todos os Lançamentos TMDB
							</button>
						{/if}
					</div>
				{:else}
					<div class="wall-header-summary">
						<span class="total-releases-pill">
							<Icon i="film" wh={14} />
							<span
								>{displayedEvents.length}
								{displayedEvents.length === 1 ? "estreia" : "estreias"} em {dateRange.title}</span
							>
						</span>
					</div>

					<div class="wall-days-stack">
						{#each wallGroups as group (group.dateStr)}
							<section class="wall-day-section" class:is-today={group.isToday}>
								<header class="wall-day-header">
									<div class="day-header-left">
										<RelativeDateBadge date={group.date} size="md" />
										<h4 class="day-title">
											{group.date.toLocaleString(dateLocale, {
												weekday: "long",
												day: "numeric",
												month: "long",
											})}
										</h4>
									</div>
									<span class="day-count-tag">
										{group.events.length}
										{group.events.length === 1 ? "título" : "títulos"}
									</span>
								</header>

								<div class="wall-grid">
									{#each group.events as ev (ev.id)}
										{@const poster = getPosterSrc(ev)}
										{@const isMarked = isEventWatched(ev)}
										{@const masked = isSpoilerMasked(ev)}
										<a
											href={resolve(getMediaHref(ev))}
											class="wall-card"
											class:is-tv={ev.mediaType === "tv"}
											class:is-watched={isMarked}
										>
											<div class="poster-container">
												{#if poster}
													<img
														src={poster}
														alt={ev.title}
														loading="lazy"
														decoding="async"
													/>
												{:else}
													<div class="poster-fallback">
														<Icon
															i={ev.mediaType === "movie" ? "film" : "tv"}
															wh={32}
														/>
													</div>
												{/if}

												<!-- Overlays -->
												<div class="top-overlays">
													<span class="media-type-badge">
														{ev.mediaType === "movie"
															? t("dashboard.type_movie")
															: t("dashboard.type_show")}
													</span>
													{#if ev.isPremiere}
														<span class="event-kind-pill premiere">
															{ev.premiereType === "series"
																? t("calendar.series_premiere")
																: t("calendar.season_premiere")}
														</span>
													{:else if ev.isFinale}
														<span class="event-kind-pill finale">
															{t("calendar.season_finale")}
														</span>
													{:else if ev.episodeNumber}
														<span class="ep-code-badge">
															S{ev.seasonNumber} • E{ev.episodeNumber}
														</span>
													{/if}
												</div>

												{#if ev.inLibrary && ev.status}
													<div class="bottom-overlays">
														<span
															class="status-badge status-{ev.status.toLowerCase()}"
														>
															<span class="status-dot"></span>
															<span>{ev.status}</span>
														</span>
													</div>
												{/if}
											</div>

											<div class="card-meta">
												<span class="title" title={ev.title}>{ev.title}</span>
												{#if ev.episodeName}
													<span
														class="ep-name"
														class:spoiler-masked={masked}
														title={masked
															? t("calendar.spoiler_hidden")
															: ev.episodeName}
													>
														{masked
															? t("calendar.spoiler_hidden")
															: ev.episodeName}
													</span>
												{/if}
											</div>
										</a>
									{/each}
								</div>
							</section>
						{/each}
					</div>
				{/if}
			</div>

			<!-- AGENDA VIEW -->
		{:else if viewMode === "agenda"}
			<div class="agenda-container">
				{#if agendaSections.length === 0}
					<div class="empty-state">
						<Icon i="calendar" wh={48} />
						<h3>No scheduled releases</h3>
						<p>No premieres or episode air dates found for this period.</p>
						{#if scopeFilter === "library"}
							<button
								class="pill-btn primary"
								onclick={() => (scopeFilter = "all")}
							>
								View All TMDB Releases
							</button>
						{/if}
					</div>
				{:else}
					{#each agendaSections as section (section.key)}
						<div class="agenda-section-block">
							<h3 class="agenda-section-heading">{section.label}</h3>
							{#each section.groups as group (group.dateStr)}
								<div class="agenda-group">
									<div class="agenda-date-header">
										<RelativeDateBadge date={group.date} size="md" />
										<span class="agenda-date-main">
											{group.date.toLocaleString(dateLocale, {
												weekday: "long",
												month: "long",
												day: "numeric",
												year: "numeric",
											})}
										</span>
									</div>

									<div class="agenda-events-list">
										{#each group.events as ev (ev.id)}
											{@const poster = getPosterSrc(ev)}
											{@const isMarked = isEventWatched(ev)}
											{@const isMarking = Boolean(markingEpisodeIds[ev.id])}
											{@const masked = isSpoilerMasked(ev)}
											{@const isOverdue =
												ev.releaseDate < todayIsoStr &&
												!isMarked &&
												ev.status !== "FINISHED"}
											<div
												class="agenda-event-card"
												class:is-watched={isMarked}
											>
												<a
													href={resolve(getMediaHref(ev))}
													class="agenda-event-link"
												>
													<div class="agenda-thumb">
														{#if poster}
															<img src={poster} alt={ev.title} loading="lazy" />
														{:else}
															<div class="fallback-icon">
																<Icon
																	i={ev.mediaType === "movie" ? "film" : "tv"}
																	wh={24}
																/>
															</div>
														{/if}
													</div>

													<div class="agenda-details">
														<div class="agenda-top-row">
															<h4 class="agenda-title">{ev.title}</h4>
															<div class="agenda-badges">
																{#if ev.episodeNumber}
																	<span class="badge ep">
																		S{ev.seasonNumber} · E{ev.episodeNumber}
																	</span>
																{:else}
																	<span class="badge movie"
																		>{t("dashboard.type_movie")}</span
																	>
																{/if}
																{#if ev.isPremiere}
																	<span class="badge premiere">
																		{ev.premiereType === "series"
																			? t("calendar.series_premiere")
																			: t("calendar.season_premiere")}
																	</span>
																{:else if ev.isFinale}
																	<span class="badge finale">
																		{t("calendar.season_finale")}
																	</span>
																{/if}
																{#if ev.inLibrary && ev.status}
																	<span class="badge status">{ev.status}</span>
																{/if}
																{#if isMarked}
																	<span class="badge watched">
																		{t("calendar.watched_done")}
																	</span>
																{:else if isOverdue}
																	<span class="badge overdue"
																		>{t("calendar.overdue")}</span
																	>
																{/if}
															</div>
														</div>

														{#if ev.episodeName}
															<span
																class="agenda-ep-title"
																class:spoiler-masked={masked}
															>
																{masked
																	? t("calendar.spoiler_hidden")
																	: ev.episodeName}
															</span>
														{/if}

														{#if ev.overview && !masked}
															<p class="agenda-overview">{ev.overview}</p>
														{/if}
													</div>
												</a>

												{#if ev.mediaType === "tv" && ev.episodeNumber && ev.inLibrary}
													<button
														type="button"
														class="agenda-watch-btn"
														class:is-done={isMarked}
														disabled={isMarking || isMarked}
														onclick={(e) => markCalendarEpisodeWatched(ev, e)}
														title={t("calendar.mark_watched")}
													>
														{#if isMarking}
															<SpinnerTiny />
														{:else}
															<Icon i="check" wh={14} />
														{/if}
														<span>{t("calendar.mark_watched")}</span>
													</button>
												{/if}
											</div>
										{/each}
									</div>
								</div>
							{/each}
						</div>
					{/each}
				{/if}
			</div>
		{/if}
	{/if}

	{#if activeDayModalDate && activeDayModalEvents.length > 0}
		<CalendarDayModal
			dateStr={activeDayModalDate}
			events={activeDayModalEvents}
			markingIds={markingEpisodeIds}
			watchedIds={watchedEpisodeIds}
			todayStr={todayIsoStr}
			{hideSpoilers}
			onClose={closeDayModal}
			onMarkEpisodeWatched={markCalendarEpisodeWatched}
		/>
	{/if}

	<CalendarSubscribeModal
		bind:open={subscribeModalOpen}
		{typeFilter}
		statusesParam={statusFilterStr}
		{hideWatched}
		{hideSpoilers}
	/>

	<CalendarWebhookModal bind:open={webhookModalOpen} />
</div>

<style lang="scss">
	.calendar-page {
		max-width: 1400px;
		margin: 0 auto;
		padding: 24px 20px 80px;
		display: flex;
		flex-direction: column;
		gap: 20px;
		min-height: calc(100vh - 120px);
	}

	.calendar-toolbar {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 16px;
		background: $card-bg;
		border: 1px solid $card-border;
		border-radius: $radius-lg;
		padding: 16px 20px;
		box-shadow: $card-shadow;
	}

	.left-controls {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 20px;

		.title-with-icon {
			display: flex;
			align-items: center;
			gap: 10px;
			color: $text-color;

			.page-title {
				margin: 0;
				font-size: 20px;
				font-weight: 700;
				letter-spacing: -0.01em;
			}
		}

		.nav-cluster {
			display: flex;
			align-items: center;
			gap: 8px;

			.icon-btn {
				display: flex;
				align-items: center;
				justify-content: center;
				width: 32px;
				height: 32px;
				border-radius: 8px;
				background: rgba(255, 255, 255, 0.06);
				border: 1px solid rgba(255, 255, 255, 0.1);
				color: #ffffff;
				cursor: pointer;
				transition: background 120ms ease;

				&:hover {
					background: rgba(255, 255, 255, 0.14);
				}
			}

			.today-btn {
				padding: 5px 12px;
				border-radius: 8px;
				background: rgba(255, 255, 255, 0.08);
				border: 1px solid rgba(255, 255, 255, 0.12);
				color: #ffffff;
				font-size: 13px;
				font-weight: 600;
				cursor: pointer;
				transition: background 120ms ease;

				&:hover {
					background: rgba(255, 255, 255, 0.16);
				}
			}

			.period-title {
				margin: 0 0 0 8px;
				font-size: 16px;
				font-weight: 700;
				color: #f1f5f9;
			}
		}
	}

	.right-controls {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 12px;

		.webhook-btn {
			display: inline-flex;
			align-items: center;
			gap: 7px;
			padding: 7px 14px;
			border-radius: 10px;
			background: rgba(14, 18, 28, 0.85);
			border: 1px solid rgba(255, 255, 255, 0.1);
			color: rgba(255, 255, 255, 0.75);
			fill: rgba(255, 255, 255, 0.75);
			font-size: 13px;
			font-weight: 600;
			cursor: pointer;
			transition: all 180ms ease;

			&:hover {
				background: rgba(255, 255, 255, 0.08);
				border-color: rgba(54, 186, 152, 0.4);
				color: #ffffff;
				fill: #ffffff;
			}

			&.has-webhook {
				border-color: rgba(54, 186, 152, 0.35);
				background: rgba(54, 186, 152, 0.1);
				color: #36ba98;
				fill: #36ba98;

				&:hover {
					background: rgba(54, 186, 152, 0.2);
					border-color: rgba(54, 186, 152, 0.6);
				}
			}

			.active-dot {
				width: 7px;
				height: 7px;
				border-radius: 50%;
				background: #36ba98;
				box-shadow: 0 0 8px rgba(54, 186, 152, 0.8);
			}
		}
	}

	.pill-group {
		display: inline-flex;
		background: rgba(14, 18, 28, 0.85);
		border: 1px solid rgba(255, 255, 255, 0.08);
		border-radius: 10px;
		padding: 3px;
		gap: 2px;

		.pill-btn {
			padding: 5px 12px;
			border-radius: 8px;
			background: transparent;
			border: none;
			color: rgba(255, 255, 255, 0.65);
			font-size: 13px;
			font-weight: 600;
			cursor: pointer;
			transition:
				background 150ms ease,
				color 150ms ease;

			&:hover:not(.active) {
				color: #ffffff;
				background: rgba(255, 255, 255, 0.05);
			}

			&.active {
				background: #f59e0b;
				color: #0b0e14;
				box-shadow: 0 2px 8px rgba(245, 158, 11, 0.35);
			}
		}
	}

	.active-watching-toggle {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		padding: 7px 14px;
		border-radius: 10px;
		background: rgba(14, 18, 28, 0.85);
		border: 1px solid rgba(255, 255, 255, 0.1);
		color: rgba(255, 255, 255, 0.7);
		font-size: 13px;
		font-weight: 600;
		cursor: pointer;
		transition: all 140ms ease;

		.active-dot {
			width: 7px;
			height: 7px;
			border-radius: 50%;
			background: rgba(255, 255, 255, 0.3);
			transition: all 140ms ease;

			&.is-on {
				background: #34d399;
				box-shadow: 0 0 8px #34d399;
			}
		}

		.watching-count {
			padding: 1px 6px;
			border-radius: 999px;
			background: rgba(255, 255, 255, 0.1);
			font-size: 11px;
			font-weight: 700;
			color: #e2e8f0;
		}

		&:hover {
			background: rgba(255, 255, 255, 0.08);
			border-color: rgba(255, 255, 255, 0.2);
			color: #ffffff;
		}

		&.active {
			background: rgba(16, 185, 129, 0.16);
			border-color: rgba(52, 211, 153, 0.45);
			color: #6ee7b7;
			box-shadow: 0 0 14px rgba(52, 211, 153, 0.2);

			.watching-count {
				background: rgba(52, 211, 153, 0.28);
				color: #ffffff;
			}
		}
	}

	.loading-state {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		padding: 80px 20px;
		gap: 16px;
		color: rgba(255, 255, 255, 0.7);
	}

	/* MONTH VIEW STYLES */
	.month-container {
		display: flex;
		flex-direction: column;
		border: 1px solid rgba(255, 255, 255, 0.08);
		border-radius: 18px;
		overflow: hidden;
		background: rgba(18, 22, 32, 0.65);
		backdrop-filter: blur(12px);
		-webkit-backdrop-filter: blur(12px);
		box-shadow: 0 8px 30px rgba(0, 0, 0, 0.4);
	}

	.month-header-row {
		display: grid;
		grid-template-columns: repeat(7, 1fr);
		background: rgba(25, 31, 46, 0.85);
		border-bottom: 1px solid rgba(255, 255, 255, 0.08);

		.day-name {
			padding: 12px 8px;
			text-align: center;
			font-size: 13px;
			font-weight: 700;
			letter-spacing: 0.04em;
			text-transform: uppercase;
			color: rgba(255, 255, 255, 0.6);
		}
	}

	.month-grid {
		display: grid;
		grid-template-columns: repeat(7, 1fr);
		grid-auto-rows: minmax(120px, 1fr);
		gap: 1px;
		background: rgba(255, 255, 255, 0.05);

		.month-cell {
			background: #0f141e;
			padding: 8px;
			display: flex;
			flex-direction: column;
			gap: 6px;
			min-width: 0;
			min-height: 120px;
			height: 100%;
			overflow: hidden;
			position: relative;
			transition: background 120ms ease;

			&:hover {
				background: #141a27;
			}

			&.other-month {
				opacity: 0.45;
				background: #0b0e15;
			}

			&.is-today {
				background: rgba(99, 102, 241, 0.08);
				box-shadow: inset 0 0 0 1.5px rgba(99, 102, 241, 0.6);

				.day-number {
					color: #fbbf24;
					font-weight: 800;
				}
			}

			.cell-top {
				display: flex;
				justify-content: space-between;
				align-items: center;
				flex-shrink: 0;

				.day-number {
					font-size: 13px;
					font-weight: 600;
					color: rgba(255, 255, 255, 0.85);
				}

				.day-count-badge {
					font-size: 11px;
					font-weight: 700;
					padding: 1px 6px;
					border-radius: 999px;
					background: rgba(255, 255, 255, 0.1);
					color: rgba(255, 255, 255, 0.7);
					cursor: pointer;
					border: none;
					transition: all 120ms ease;

					&:hover {
						background: rgba(99, 102, 241, 0.4);
						color: #ffffff;
					}
				}
			}

			.cell-events {
				display: flex;
				flex-direction: column;
				gap: 4px;
				overflow-y: auto;
				overflow-x: hidden;
				flex: 1;
				min-height: 0;
				max-height: 90px;
				scrollbar-width: thin;

				.mini-event-chip {
					display: flex;
					align-items: center;
					gap: 6px;
					padding: 3px 6px;
					border-radius: 6px;
					background: rgba(22, 27, 40, 0.9);
					border: 1px solid rgba(255, 255, 255, 0.08);
					text-decoration: none;
					color: #e2e8f0;
					font-size: 11.5px;
					line-height: 1.2;
					flex-shrink: 0;
					transition:
						background 120ms ease,
						border-color 120ms ease;

					&:hover {
						background: rgba(30, 36, 52, 1);
						border-color: rgba(99, 102, 241, 0.4);
					}

					.chip-dot {
						width: 6px;
						height: 6px;
						border-radius: 50%;
						background: #f59e0b;
						flex-shrink: 0;
					}

					&.is-show .chip-dot {
						background: #f59e0b;
					}

					.chip-title {
						white-space: nowrap;
						overflow: hidden;
						text-overflow: ellipsis;
					}
				}

				.more-events-btn {
					display: flex;
					align-items: center;
					justify-content: center;
					padding: 2px 6px;
					border-radius: 5px;
					background: rgba(99, 102, 241, 0.15);
					border: 1px dashed rgba(99, 102, 241, 0.4);
					color: #a5b4fc;
					font-size: 11px;
					font-weight: 600;
					cursor: pointer;
					margin-top: 1px;
					flex-shrink: 0;
					transition: all 120ms ease;

					&:hover {
						background: rgba(99, 102, 241, 0.3);
						border-color: #fbbf24;
						color: #ffffff;
					}
				}
			}
		}
	}

	/* WEEK VIEW STYLES */
	.week-container {
		border: 1px solid rgba(255, 255, 255, 0.08);
		border-radius: 18px;
		overflow: hidden;
		background: rgba(18, 22, 32, 0.65);
		backdrop-filter: blur(12px);
		-webkit-backdrop-filter: blur(12px);
	}

	.week-grid {
		display: grid;
		grid-template-columns: repeat(7, 1fr);
		gap: 1px;
		background: rgba(255, 255, 255, 0.05);

		.week-col {
			background: #0f141e;
			display: flex;
			flex-direction: column;
			min-width: 0;
			min-height: 500px;

			&.is-today {
				background: rgba(99, 102, 241, 0.05);
				.week-col-header {
					background: rgba(99, 102, 241, 0.15);
					border-bottom: 2px solid #f59e0b;
					.week-day-number {
						color: #fbbf24;
						font-weight: 800;
					}
				}
			}

			.week-col-header {
				padding: 12px 10px;
				display: flex;
				flex-direction: column;
				align-items: center;
				gap: 4px;
				background: rgba(25, 31, 46, 0.85);
				border-bottom: 1px solid rgba(255, 255, 255, 0.08);

				.week-day-name {
					font-size: 12px;
					font-weight: 700;
					text-transform: uppercase;
					color: rgba(255, 255, 255, 0.6);
				}

				.week-day-number {
					font-size: 18px;
					font-weight: 700;
					color: #ffffff;
				}
			}

			.week-col-events {
				padding: 10px;
				display: flex;
				flex-direction: column;
				gap: 10px;
				overflow-y: auto;
				flex: 1;

				.no-events-placeholder {
					display: flex;
					align-items: center;
					justify-content: center;
					height: 100px;
					color: rgba(255, 255, 255, 0.25);
					font-size: 12px;
				}

				.week-event-card {
					display: flex;
					flex-direction: column;
					gap: 8px;
					padding: 10px;
					border-radius: 12px;
					background: rgba(22, 27, 40, 0.8);
					border: 1px solid rgba(255, 255, 255, 0.08);
					text-decoration: none;
					transition:
						transform 140ms ease,
						background 140ms ease,
						border-color 140ms ease;

					&:hover {
						transform: translateY(-2px);
						background: rgba(28, 35, 50, 0.95);
						border-color: rgba(99, 102, 241, 0.35);
					}

					.card-thumb {
						width: 100%;
						aspect-ratio: 16 / 9;
						border-radius: 8px;
						overflow: hidden;
						background: #000000;

						img {
							width: 100%;
							height: 100%;
							object-fit: cover;
						}

						.fallback-icon {
							width: 100%;
							height: 100%;
							display: flex;
							align-items: center;
							justify-content: center;
							color: rgba(255, 255, 255, 0.25);
						}
					}

					.card-content {
						display: flex;
						flex-direction: column;
						gap: 3px;

						.event-title {
							font-size: 13.5px;
							font-weight: 700;
							color: #ffffff;
							line-height: 1.3;
						}

						.ep-tag {
							font-size: 11.5px;
							font-weight: 600;
							color: #fbbf24;
						}

						.ep-name {
							font-size: 11.5px;
							color: rgba(255, 255, 255, 0.65);
							white-space: nowrap;
							overflow: hidden;
							text-overflow: ellipsis;
						}

						.movie-tag {
							font-size: 11.5px;
							font-weight: 600;
							color: #fbbf24;
						}

						.library-tag {
							align-self: flex-start;
							margin-top: 4px;
							font-size: 10.5px;
							font-weight: 600;
							text-transform: uppercase;
							letter-spacing: 0.04em;
							padding: 2px 6px;
							border-radius: 4px;
							background: rgba(99, 102, 241, 0.15);
							color: #a5b4fc;
						}
					}
				}
			}
		}
	}

	/* AGENDA VIEW STYLES */
	.agenda-container {
		display: flex;
		flex-direction: column;
		gap: 24px;
	}

	.agenda-group {
		display: flex;
		flex-direction: column;
		gap: 12px;

		.agenda-date-header {
			display: flex;
			align-items: baseline;
			gap: 12px;
			padding-bottom: 6px;
			border-bottom: 1px solid rgba(255, 255, 255, 0.08);

			.agenda-date-main {
				font-size: 16px;
				font-weight: 700;
				color: #ffffff;
			}
		}

		.agenda-events-list {
			display: grid;
			grid-template-columns: repeat(auto-fill, minmax(360px, 1fr));
			gap: 14px;

			@media screen and (max-width: 480px) {
				grid-template-columns: 1fr;
			}
		}

		.agenda-event-card {
			display: flex;
			gap: 14px;
			padding: 14px;
			border-radius: 14px;
			background: rgba(22, 27, 40, 0.7);
			border: 1px solid rgba(255, 255, 255, 0.08);
			text-decoration: none;
			backdrop-filter: blur(12px);
			-webkit-backdrop-filter: blur(12px);
			transition:
				transform 140ms ease,
				background 140ms ease,
				border-color 140ms ease;

			&:hover {
				transform: translateY(-2px);
				background: rgba(28, 35, 52, 0.9);
				border-color: rgba(99, 102, 241, 0.35);
			}

			.agenda-thumb {
				width: 75px;
				height: 110px;
				flex-shrink: 0;
				border-radius: 8px;
				overflow: hidden;
				background: #000000;

				img {
					width: 100%;
					height: 100%;
					object-fit: cover;
				}

				.fallback-icon {
					width: 100%;
					height: 100%;
					display: flex;
					align-items: center;
					justify-content: center;
					color: rgba(255, 255, 255, 0.25);
				}
			}

			.agenda-details {
				flex: 1;
				min-width: 0;
				display: flex;
				flex-direction: column;
				gap: 4px;

				.agenda-top-row {
					display: flex;
					align-items: flex-start;
					justify-content: space-between;
					gap: 8px;

					.agenda-title {
						margin: 0;
						font-size: 16px;
						font-weight: 700;
						color: #ffffff;
						line-height: 1.3;
					}

					.agenda-badges {
						display: flex;
						gap: 6px;
						flex-shrink: 0;

						.badge {
							font-size: 11px;
							font-weight: 700;
							padding: 2px 7px;
							border-radius: 6px;

							&.ep {
								background: rgba(99, 102, 241, 0.15);
								border: 1px solid rgba(99, 102, 241, 0.3);
								color: #a5b4fc;
							}

							&.movie {
								background: rgba(245, 158, 11, 0.15);
								border: 1px solid rgba(245, 158, 11, 0.3);
								color: #fcd34d;
							}

							&.status {
								background: rgba(255, 255, 255, 0.08);
								border: 1px solid rgba(255, 255, 255, 0.12);
								color: rgba(255, 255, 255, 0.7);
								text-transform: uppercase;
							}
						}
					}
				}

				.agenda-ep-title {
					font-size: 13px;
					font-weight: 600;
					color: rgba(255, 255, 255, 0.75);
				}

				.agenda-overview {
					margin: 4px 0 0;
					font-size: 12.5px;
					line-height: 1.4;
					color: rgba(255, 255, 255, 0.6);
					display: -webkit-box;
					-webkit-line-clamp: 2;
					line-clamp: 2;
					-webkit-box-orient: vertical;
					overflow: hidden;
				}
			}
		}
	}

	.empty-state {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		padding: 80px 20px;
		gap: 12px;
		text-align: center;
		color: rgba(255, 255, 255, 0.5);

		h3 {
			margin: 0;
			font-size: 18px;
			color: #ffffff;
		}

		p {
			margin: 0;
			font-size: 14px;
			max-width: 400px;
		}

		.pill-btn.primary {
			background: #f59e0b;
			color: #ffffff;
			margin-top: 12px;
			padding: 8px 18px;
			border-radius: 8px;
			border: none;
			font-weight: 600;
			cursor: pointer;
			transition: background 150ms ease;

			&:hover {
				background: #4f46e5;
			}
		}
	}

	/* WALL GRID VIEW STYLES */
	.wall-container {
		display: flex;
		flex-direction: column;
		gap: 24px;
		width: 100%;

		.wall-header-summary {
			display: flex;
			align-items: center;
			justify-content: space-between;

			.total-releases-pill {
				display: inline-flex;
				align-items: center;
				gap: 8px;
				padding: 6px 14px;
				border-radius: 999px;
				background: rgba(255, 255, 255, 0.06);
				border: 1px solid rgba(255, 255, 255, 0.1);
				font-size: 13px;
				font-weight: 600;
				color: #e2e8f0;
				box-shadow: 0 4px 12px rgba(0, 0, 0, 0.2);
			}
		}

		.wall-days-stack {
			display: flex;
			flex-direction: column;
			gap: 28px;
		}

		.wall-day-section {
			display: flex;
			flex-direction: column;
			gap: 14px;
			padding: 16px 20px 22px;
			border-radius: 20px;
			background: rgba(18, 22, 34, 0.55);
			border: 1px solid rgba(255, 255, 255, 0.07);
			box-shadow: 0 8px 24px rgba(0, 0, 0, 0.25);
			backdrop-filter: blur(14px);
			-webkit-backdrop-filter: blur(14px);
			transition: border-color 200ms ease;

			&.is-today {
				background: rgba(22, 28, 48, 0.7);
				border-color: rgba(99, 102, 241, 0.35);
				box-shadow:
					0 8px 32px rgba(0, 0, 0, 0.35),
					0 0 24px rgba(99, 102, 241, 0.12);
			}

			.wall-day-header {
				display: flex;
				align-items: center;
				justify-content: space-between;
				gap: 12px;
				padding-bottom: 10px;
				border-bottom: 1px solid rgba(255, 255, 255, 0.08);

				.day-header-left {
					display: flex;
					align-items: center;
					gap: 12px;
					flex-wrap: wrap;

					.day-title {
						margin: 0;
						font-size: 17px;
						font-weight: 700;
						color: #ffffff;
					}
				}

				.day-count-tag {
					font-size: 12px;
					font-weight: 600;
					color: rgba(255, 255, 255, 0.5);
				}
			}

			.wall-grid {
				display: grid;
				grid-template-columns: repeat(auto-fill, minmax(170px, 1fr));
				gap: 16px;

				@media screen and (max-width: 600px) {
					grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
					gap: 12px;
				}
			}

			.wall-card {
				position: relative;
				display: flex;
				flex-direction: column;
				gap: 8px;
				text-decoration: none;
				border-radius: 14px;
				overflow: hidden;
				transition:
					transform 200ms cubic-bezier(0.16, 1, 0.3, 1),
					box-shadow 200ms cubic-bezier(0.16, 1, 0.3, 1);

				&:hover {
					transform: translateY(-4px) scale(1.02);

					.poster-container {
						box-shadow:
							0 12px 30px rgba(0, 0, 0, 0.6),
							0 0 20px rgba(99, 102, 241, 0.25);
						border-color: rgba(255, 255, 255, 0.25);

						img {
							transform: scale(1.04);
						}
					}

					.card-meta .title {
						color: #a5b4fc;
					}
				}

				.poster-container {
					position: relative;
					width: 100%;
					aspect-ratio: 2 / 3;
					border-radius: 12px;
					overflow: hidden;
					background: #0d111a;
					border: 1px solid rgba(255, 255, 255, 0.1);
					box-shadow: 0 4px 14px rgba(0, 0, 0, 0.35);
					transition:
						box-shadow 200ms ease,
						border-color 200ms ease;

					img {
						width: 100%;
						height: 100%;
						object-fit: cover;
						display: block;
						transition: transform 300ms ease;
					}

					.poster-fallback {
						width: 100%;
						height: 100%;
						display: flex;
						align-items: center;
						justify-content: center;
						color: rgba(255, 255, 255, 0.25);
						background: rgba(255, 255, 255, 0.03);
					}

					.top-overlays {
						position: absolute;
						top: 6px;
						left: 6px;
						right: 6px;
						display: flex;
						align-items: center;
						justify-content: space-between;
						gap: 4px;
						pointer-events: none;

						.media-type-badge {
							padding: 2px 6px;
							border-radius: 4px;
							background: rgba(0, 0, 0, 0.65);
							border: 1px solid rgba(255, 255, 255, 0.15);
							font-size: 9.5px;
							font-weight: 700;
							color: #e2e8f0;
							text-transform: uppercase;
							letter-spacing: 0.4px;
							backdrop-filter: blur(4px);
						}

						.ep-code-badge {
							padding: 2px 6px;
							border-radius: 4px;
							background: rgba(99, 102, 241, 0.85);
							font-size: 9.5px;
							font-weight: 700;
							color: #ffffff;
							letter-spacing: 0.4px;
							box-shadow: 0 2px 6px rgba(0, 0, 0, 0.3);
						}
					}

					.bottom-overlays {
						position: absolute;
						bottom: 6px;
						left: 6px;
						right: 6px;
						display: flex;
						align-items: center;
						gap: 4px;
						pointer-events: none;

						.status-badge {
							display: inline-flex;
							align-items: center;
							gap: 4px;
							padding: 2px 7px;
							border-radius: 4px;
							background: rgba(15, 23, 42, 0.88);
							border: 1px solid rgba(255, 255, 255, 0.15);
							font-size: 10px;
							font-weight: 600;
							color: #f1f5f9;
							backdrop-filter: blur(4px);

							.status-dot {
								width: 6px;
								height: 6px;
								border-radius: 50%;
								background: #a5b4fc;
							}

							&.status-watching .status-dot {
								background: #60a5fa;
							}
							&.status-finished .status-dot {
								background: #34d399;
							}
							&.status-planned .status-dot {
								background: #fbbf24;
							}
							&.status-hold .status-dot {
								background: #fb923c;
							}
							&.status-dropped .status-dot {
								background: #f87171;
							}
						}
					}
				}

				.card-meta {
					display: flex;
					flex-direction: column;
					gap: 2px;
					padding: 0 2px;

					.title {
						font-size: 13px;
						font-weight: 700;
						color: #ffffff;
						line-height: 1.3;
						white-space: nowrap;
						overflow: hidden;
						text-overflow: ellipsis;
						transition: color 140ms ease;
					}

					.ep-name {
						font-size: 11.5px;
						font-weight: 500;
						color: rgba(255, 255, 255, 0.5);
						white-space: nowrap;
						overflow: hidden;
						text-overflow: ellipsis;
					}
				}
			}
		}
	}

	@media screen and (max-width: 900px) {
		.calendar-toolbar {
			flex-direction: column;
			align-items: stretch;

			.left-controls,
			.right-controls {
				justify-content: space-between;
			}
		}

		.week-grid {
			display: flex;
			flex-direction: column;

			.week-col {
				min-height: unset;
			}
		}
	}

	@media screen and (max-width: 600px) {
		.calendar-page {
			padding: 14px 10px 80px;
			gap: 14px;
		}

		.calendar-toolbar {
			padding: 12px 14px;
			border-radius: 14px;
			gap: 12px;
		}

		.month-container {
			overflow-x: auto;
			-webkit-overflow-scrolling: touch;
		}

		.month-header-row,
		.month-grid {
			min-width: 320px;
		}

		.month-header-row .day-name {
			font-size: 11px;
			padding: 8px 2px;
		}

		.month-grid .month-cell {
			min-height: 70px;
			padding: 4px;

			.cell-events {
				max-height: 50px;

				.mini-event-chip {
					font-size: 10px;
					padding: 2px 4px;
				}

				.more-events-btn {
					font-size: 9.5px;
					padding: 1px 3px;
				}
			}
		}
	}

	.skeleton-calendar {
		pointer-events: none;

		.skeleton-cell {
			min-height: 100px;
		}

		.skeleton-num {
			display: inline-block;
			width: 18px;
			height: 16px;
			border-radius: 4px;
		}

		.skeleton-chip {
			height: 20px;
			width: 85%;
			border-radius: 4px;
			margin-top: 8px;
		}
	}

	@keyframes shimmer {
		0% {
			background-position: -200% 0;
		}
		100% {
			background-position: 200% 0;
		}
	}

	.shimmer {
		background: linear-gradient(
			90deg,
			rgba(20, 24, 36, 0.75) 0%,
			rgba(38, 46, 68, 0.9) 50%,
			rgba(20, 24, 36, 0.75) 100%
		);
		background-size: 200% 100%;
		animation: shimmer 1.8s infinite ease-in-out;
	}

	.agenda-event-link {
		display: flex;
		align-items: flex-start;
		gap: 16px;
		flex: 1;
		min-width: 0;
		text-decoration: none;
		color: inherit;
	}

	.agenda-watch-btn {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		padding: 7px 12px;
		border-radius: $radius-sm;
		border: 1px solid $card-border;
		background: $card-bg;
		color: $text-color;
		font-size: 12px;
		font-weight: 600;
		cursor: pointer;
		flex-shrink: 0;
		align-self: center;
		transition:
			border-color $transition-fast,
			color $transition-fast;

		&:hover:not(:disabled) {
			border-color: $success;
			color: $success;
		}

		&.is-done {
			background: rgba(16, 185, 129, 0.15);
			border-color: $success;
			color: $success;
		}
	}

	.badge.overdue {
		background: rgba(245, 158, 11, 0.15);
		color: $warn;
	}

	.spoiler-blur {
		filter: blur(5px);
		transition: filter 150ms ease;
		user-select: none;

		&:hover {
			filter: blur(0);
		}
	}

	.spoiler-masked {
		font-style: italic;
		opacity: 0.7;
	}

	.is-watched {
		opacity: 0.65;
	}

	/* Upcoming Countdown Hero Strip */
	.upcoming-strip {
		display: flex;
		flex-direction: column;
		gap: 10px;
		padding: 14px 16px;
		border-radius: $radius-md;
		background: linear-gradient(
			135deg,
			rgba(99, 102, 241, 0.1),
			rgba(15, 23, 42, 0.45)
		);
		border: 1px solid rgba(99, 102, 241, 0.28);
	}

	.upcoming-header {
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: 13px;
		font-weight: 700;
		text-transform: uppercase;
		letter-spacing: 0.04em;
		color: $text-color;

		.upcoming-count {
			padding: 2px 7px;
			border-radius: 999px;
			font-size: 11px;
			background: rgba(99, 102, 241, 0.25);
			color: #c7d2fe;
		}
	}

	.upcoming-scroll {
		display: flex;
		gap: 12px;
		overflow-x: auto;
		padding-bottom: 4px;
		scroll-snap-type: x proximity;
	}

	.upcoming-card {
		flex: 0 0 250px;
		scroll-snap-align: start;
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 8px 10px;
		border-radius: $radius-md;
		background: $card-bg;
		border: 1px solid $card-border;
		text-decoration: none;
		color: inherit;
		transition:
			border-color $transition-fast,
			transform $transition-fast;

		&:hover {
			border-color: $brand-color;
			transform: translateY(-1px);
		}

		&.is-today {
			border-color: rgba(16, 185, 129, 0.5);
			background: rgba(16, 185, 129, 0.08);
		}
	}

	.upcoming-poster {
		width: 42px;
		height: 62px;
		border-radius: 6px;
		overflow: hidden;
		flex-shrink: 0;
		background: $accent-color;
		display: flex;
		align-items: center;
		justify-content: center;

		img {
			width: 100%;
			height: 100%;
			object-fit: cover;
		}
	}

	.upcoming-info {
		display: flex;
		flex-direction: column;
		gap: 4px;
		min-width: 0;
		flex: 1;
	}

	.upcoming-badges {
		display: flex;
		align-items: center;
		gap: 5px;
		flex-wrap: wrap;
	}

	.countdown-pill {
		font-size: 10px;
		font-weight: 800;
		padding: 2px 6px;
		border-radius: 999px;
		background: rgba(99, 102, 241, 0.2);
		color: #a5b4fc;

		&.is-today {
			background: rgba(16, 185, 129, 0.22);
			color: #6ee7b7;
		}
	}

	.upcoming-title {
		font-size: 13px;
		font-weight: 700;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.upcoming-sub {
		font-size: 11.5px;
		color: $text-muted;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	/* Premiere & Finale Badges */
	.event-kind-pill,
	.badge.premiere,
	.badge.finale,
	.badge.watched {
		font-size: 10px;
		font-weight: 800;
		padding: 2px 6px;
		border-radius: 5px;
		text-transform: uppercase;
		letter-spacing: 0.03em;
	}

	.event-kind-pill.premiere,
	.badge.premiere {
		background: rgba(245, 158, 11, 0.2);
		color: #fbbf24;
		border: 1px solid rgba(245, 158, 11, 0.4);
	}

	.event-kind-pill.finale,
	.badge.finale {
		background: rgba(244, 63, 94, 0.2);
		color: #fb7185;
		border: 1px solid rgba(244, 63, 94, 0.4);
	}

	.badge.watched {
		background: rgba(16, 185, 129, 0.2);
		color: #6ee7b7;
	}

	.chip-tag {
		font-size: 9px;
		font-weight: 900;
		padding: 1px 4px;
		border-radius: 3px;
		flex-shrink: 0;
		margin-left: auto;

		&.premiere {
			background: rgba(245, 158, 11, 0.25);
			color: #fbbf24;
		}

		&.finale {
			background: rgba(244, 63, 94, 0.25);
			color: #fb7185;
		}
	}

	/* Week Card Link & Quick Watch */
	.week-event-card {
		display: flex;
		align-items: stretch;
		gap: 6px;
		position: relative;

		.week-card-link {
			display: flex;
			gap: 8px;
			flex: 1;
			min-width: 0;
			text-decoration: none;
			color: inherit;
		}

		.week-tags-row {
			display: flex;
			align-items: center;
			gap: 4px;
			flex-wrap: wrap;
		}

		.week-watch-btn {
			align-self: flex-start;
			width: 24px;
			height: 24px;
			padding: 0;
			border-radius: 6px;
			border: 1px solid $card-border;
			background: $accent-color;
			color: $text-muted;
			display: inline-flex;
			align-items: center;
			justify-content: center;
			flex-shrink: 0;

			&:hover:not(:disabled) {
				border-color: $success;
				color: $success;
			}

			&.is-done {
				background: rgba(16, 185, 129, 0.2);
				border-color: $success;
				color: $success;
			}
		}
	}

	/* Agenda Section Grouping */
	.agenda-section-block {
		display: flex;
		flex-direction: column;
		gap: 14px;
		margin-bottom: 18px;
	}

	.agenda-section-heading {
		margin: 0;
		font-size: 14px;
		font-weight: 800;
		text-transform: uppercase;
		letter-spacing: 0.06em;
		color: $brand-color;
		padding-bottom: 6px;
		border-bottom: 1px solid $card-border;
	}

	/* Expandable Filters Drawer & Actions Dropdown */
	.toolbar-action-btn {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 6px 12px;
		border-radius: 999px;
		border: 1px solid $card-border;
		background: $card-bg;
		color: $text-color;
		font-size: 12.5px;
		font-weight: 600;
		cursor: pointer;

		&.active {
			border-color: $brand-color;
			background: rgba(99, 102, 241, 0.16);
			color: #c7d2fe;
		}
	}

	.actions-menu-wrap {
		position: relative;
	}

	.actions-dropdown {
		position: absolute;
		top: calc(100% + 8px);
		right: 0;
		z-index: 30;
		min-width: 210px;
		padding: 6px;
		border-radius: $radius-md;
		background: $card-bg;
		border: 1px solid $card-border;
		box-shadow: 0 12px 30px rgba(0, 0, 0, 0.45);
		display: flex;
		flex-direction: column;
		gap: 2px;

		.dropdown-item {
			display: flex;
			align-items: center;
			gap: 10px;
			width: 100%;
			padding: 9px 12px;
			border-radius: $radius-sm;
			font-size: 13px;
			font-weight: 600;
			color: $text-color;
			text-align: left;

			&:hover {
				background: $accent-color;
			}

			.active-dot {
				margin-left: auto;
			}
		}
	}

	.filters-drawer {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
		gap: 14px;
		padding: 14px 16px;
		border-radius: $radius-md;
		background: $card-bg;
		border: 1px solid $card-border;
		box-shadow: 0 8px 24px rgba(0, 0, 0, 0.25);

		.drawer-group {
			display: flex;
			flex-direction: column;
			gap: 8px;
		}

		.drawer-label {
			font-size: 11px;
			font-weight: 800;
			text-transform: uppercase;
			letter-spacing: 0.05em;
			color: $text-muted;
		}

		.drawer-toggles {
			display: flex;
			flex-wrap: wrap;
			gap: 8px;

			.pill-btn {
				display: inline-flex;
				align-items: center;
				gap: 6px;
			}
		}
	}

	/* Mobile Responsiveness */
	@media (max-width: 720px) {
		.calendar-page {
			padding: 14px 10px 70px;
			gap: 14px;
		}

		.calendar-toolbar {
			gap: 10px;

			.right-controls {
				width: 100%;
				flex-wrap: wrap;
				overflow-x: visible;
				gap: 8px;
			}
		}

		.month-cell {
			min-height: 76px;
			padding: 4px;

			.mini-event-chip {
				padding: 2px 4px;
				font-size: 10px;
			}
		}

		.week-grid {
			display: flex;
			overflow-x: auto;
			scroll-snap-type: x mandatory;
			gap: 10px;
			padding-bottom: 6px;

			.week-col {
				flex: 0 0 78vw;
				max-width: 300px;
				scroll-snap-align: start;
			}
		}
	}
</style>
