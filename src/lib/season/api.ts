import { req } from "../util/api";
import { notify } from "../util/notify";
import type {
	Activity,
	Watched,
	WatchedEpisodeSetResponse,
	WatchedSeasonSetResponse,
	WatchedStatus,
} from "@/types";

interface UpdateWatchedSeasonOptions {
	status?: WatchedStatus;
	rating?: number;
}

interface UpdateWatchedEpisodeOptions {
	status?: WatchedStatus;
	rating?: number;
}

function syncWatchingSeasonLabel(watchedItem: Watched) {
	const seasons = watchedItem.watchedSeasons;
	if (!seasons || seasons.length === 0) {
		watchedItem.watchingSeason = "";
		return;
	}
	let biggestWatching = -1;
	let biggestFinished = -1;
	for (const s of seasons) {
		if (s.seasonNumber <= 0) continue;
		if (s.status === "WATCHING" && s.seasonNumber > biggestWatching) {
			biggestWatching = s.seasonNumber;
		} else if (s.status === "FINISHED" && s.seasonNumber > biggestFinished) {
			biggestFinished = s.seasonNumber;
		}
	}
	if (biggestWatching > 0) {
		watchedItem.watchingSeason = `S${biggestWatching}`;
	} else if (biggestFinished > 0) {
		watchedItem.watchingSeason = `S${biggestFinished}`;
	} else {
		watchedItem.watchingSeason = "";
	}
}

export async function updateWatchedSeason(
	watchedItem: Watched,
	seasonNumber: number,
	opts: UpdateWatchedSeasonOptions,
) {
	if (!watchedItem) {
		console.error("updateWatchedSeason: No watched item.");
		return;
	}
	const nid = notify({ text: `Saving`, type: "loading" });
	try {
		const r = await req.post<WatchedSeasonSetResponse>(`/watched/season`, {
			watchedId: watchedItem.id,
			seasonNumber: seasonNumber,
			status: opts.status,
			rating: opts.rating,
		});

		if (!watchedItem.watchedSeasons) {
			watchedItem.watchedSeasons = [r.watchedSeason];
		} else {
			if (r.update) {
				const idx = watchedItem.watchedSeasons.findIndex(
					(e) => e.id == r.watchedSeason.id,
				);
				if (idx !== -1) {
					watchedItem.watchedSeasons[idx] = r.watchedSeason;
				} else {
					console.error(
						"updateWatchedSeason: Failed to find index for season to update.",
						"r.watchedSeason:",
						r.watchedSeason,
					);
					notify({
						id: nid,
						text: "Updated but failed to reflect in UI, please reload the page.",
						type: "error",
					});
				}
			} else {
				watchedItem.watchedSeasons.push(r.watchedSeason);
			}
		}

		if (!watchedItem.activity) {
			watchedItem.activity = [];
		}
		if (r.addedActivities && r.addedActivities.length > 0) {
			watchedItem.activity.push(...r.addedActivities);
		}

		try {
			const hookResp = r?.statusChangedHookResponse;
			const updatedEps =
				(r as any)?.watchedEpisodes || (hookResp as any)?.watchedEpisodes;
			if (updatedEps && updatedEps.length > 0) {
				if (!watchedItem.watchedEpisodes) {
					watchedItem.watchedEpisodes = [];
				}
				for (const we of updatedEps) {
					const idx = watchedItem.watchedEpisodes.findIndex(
						(e) =>
							e.seasonNumber === we.seasonNumber &&
							e.episodeNumber === we.episodeNumber,
					);
					if (idx !== -1) {
						watchedItem.watchedEpisodes[idx] = we;
					} else {
						watchedItem.watchedEpisodes.push(we);
					}
				}
				watchedItem.watchedEpisodes = [...watchedItem.watchedEpisodes];
			}
			if (hookResp && Object.keys(hookResp).length > 0) {
				if (hookResp.errors && hookResp.errors.length > 0) {
					console.error(
						"statusChangedHookResponse contained errors! All possible automations may not have been completed.",
						hookResp.errors,
					);
					notify({
						type: "error",
						text: "Some automations have failed, check console for more info.",
					});
				}
				if (hookResp.addedActivities && hookResp.addedActivities.length > 0) {
					watchedItem.activity.push(...hookResp.addedActivities);
				}
				if (hookResp.newShowStatus) {
					watchedItem.status = hookResp.newShowStatus;
				}
			}

			// Merge next planned season if returned from automation hook
			const nextS = r?.nextSeason || hookResp?.nextSeason;
			if (nextS) {
				if (!watchedItem.watchedSeasons) {
					watchedItem.watchedSeasons = [nextS];
				} else {
					const nextIdx = watchedItem.watchedSeasons.findIndex(
						(s) => s.id === nextS.id || s.seasonNumber === nextS.seasonNumber,
					);
					if (nextIdx !== -1) {
						watchedItem.watchedSeasons[nextIdx] = nextS;
					} else {
						watchedItem.watchedSeasons.push(nextS);
					}
				}
			}

			if (watchedItem.watchedSeasons) {
				watchedItem.watchedSeasons = [...watchedItem.watchedSeasons];
			}
			syncWatchingSeasonLabel(watchedItem);
		} catch (err) {
			console.error("Failed to process statusChangedHookResponse", err);
			notify({
				type: "error",
				text: "Failed to process automation response, check console for more info.",
			});
		}

		notify({ id: nid, text: `Saved!`, type: "success" });
	} catch (err) {
		console.error("updateWatchedSeason: Failed!", err);
		notify({ id: nid, text: "Failed To Update!", type: "error" });
	}
}

export async function removeWatchedSeason(watchedItem: Watched, id: number) {
	const nid = notify({ text: `Removing`, type: "loading" });
	try {
		const r = await req.delete<Activity>(`/watched/season/${id}`);
		watchedItem.watchedSeasons = watchedItem.watchedSeasons?.filter(
			(s) => s.id !== id,
		);
		syncWatchingSeasonLabel(watchedItem);
		if (r) {
			if (watchedItem.activity && watchedItem.activity?.length > 0) {
				watchedItem.activity.push(r);
			} else {
				watchedItem.activity = [r];
			}
		}
		notify({ id: nid, text: `Removed!`, type: "success" });
	} catch (err) {
		console.error("removeWatchedSeason: Failed!", err);
		notify({ id: nid, text: "Failed To Remove!", type: "error" });
	}
}

export async function updateWatchedEpisode(
	watchedItem: Watched,
	seasonNumber: number,
	episodeNumber: number,
	opts: UpdateWatchedEpisodeOptions,
) {
	if (!watchedItem) {
		console.error("SeasonListEpisode: updateWatchedEpisode: No watched item.");
		return;
	}
	const nid = notify({ text: `Saving`, type: "loading" });
	try {
		const r = await req.post<WatchedEpisodeSetResponse>(`/watched/episode`, {
			watchedId: watchedItem.id,
			seasonNumber,
			episodeNumber,
			status: opts.status,
			rating: opts.rating,
		});

		if (!watchedItem.watchedEpisodes) {
			watchedItem.watchedEpisodes = [r.watchedEpisode];
		} else {
			if (r.update) {
				const idx = watchedItem.watchedEpisodes.findIndex(
					(e) => e.id == r.watchedEpisode.id,
				);
				if (idx !== -1) {
					watchedItem.watchedEpisodes[idx] = r.watchedEpisode;
				} else {
					console.error(
						"updateWatchedEpisode: Failed to find index for episode to update.",
						"r.watchedEpisode:",
						r.watchedEpisode,
					);
					notify({
						id: nid,
						text: "Updated but failed to reflect in UI, please reload the page.",
						type: "error",
					});
				}
			} else {
				watchedItem.watchedEpisodes.push(r.watchedEpisode);
			}
		}

		if (!watchedItem.activity) {
			watchedItem.activity = [];
		}
		if (r.addedActivities && r.addedActivities.length > 0) {
			watchedItem.activity.push(...r.addedActivities);
		}

		try {
			const hookResp = r?.statusChangedHookResponse;
			const updatedEps =
				(r as any)?.watchedEpisodes || (hookResp as any)?.watchedEpisodes;
			if (updatedEps && updatedEps.length > 0) {
				if (!watchedItem.watchedEpisodes) {
					watchedItem.watchedEpisodes = [];
				}
				for (const we of updatedEps) {
					const idx = watchedItem.watchedEpisodes.findIndex(
						(e) =>
							e.seasonNumber === we.seasonNumber &&
							e.episodeNumber === we.episodeNumber,
					);
					if (idx !== -1) {
						watchedItem.watchedEpisodes[idx] = we;
					} else {
						watchedItem.watchedEpisodes.push(we);
					}
				}
				watchedItem.watchedEpisodes = [...watchedItem.watchedEpisodes];
			}
			if (hookResp && Object.keys(hookResp).length > 0) {
				if (hookResp.errors && hookResp.errors.length > 0) {
					console.error(
						"episode: StatusChangedHookResponse contained errors! All possible automations may not have been completed.",
						hookResp.errors,
					);
					notify({
						type: "error",
						text: "Some automations have failed, check console for more info.",
					});
				}
				if (hookResp.addedActivities && hookResp.addedActivities.length > 0) {
					watchedItem.activity.push(...hookResp.addedActivities);
				}
				if (hookResp.watchedSeason) {
					if (!watchedItem.watchedSeasons) {
						watchedItem.watchedSeasons = [hookResp.watchedSeason];
					} else {
						const watchedSeasonIdx = watchedItem.watchedSeasons.findIndex(
							(s) => s.id === hookResp.watchedSeason?.id,
						);
						if (watchedSeasonIdx === -1) {
							watchedItem.watchedSeasons.push(hookResp.watchedSeason);
						} else {
							watchedItem.watchedSeasons[watchedSeasonIdx] =
								hookResp.watchedSeason;
						}
					}
				}
				if (hookResp.newShowStatus) {
					watchedItem.status = hookResp.newShowStatus;
				}
			}

			// Merge next planned season if returned from automation hook
			const nextS = r?.nextSeason || hookResp?.nextSeason;
			if (nextS) {
				if (!watchedItem.watchedSeasons) {
					watchedItem.watchedSeasons = [nextS];
				} else {
					const nextIdx = watchedItem.watchedSeasons.findIndex(
						(s) => s.id === nextS.id || s.seasonNumber === nextS.seasonNumber,
					);
					if (nextIdx !== -1) {
						watchedItem.watchedSeasons[nextIdx] = nextS;
					} else {
						watchedItem.watchedSeasons.push(nextS);
					}
				}
			}

			if (watchedItem.watchedSeasons) {
				watchedItem.watchedSeasons = [...watchedItem.watchedSeasons];
			}
			syncWatchingSeasonLabel(watchedItem);
		} catch (err) {
			console.error("Failed to process episode StatusChangedHookResponse", err);
			notify({
				type: "error",
				text: "Failed to process automation response, check console for more info.",
			});
		}

		notify({ id: nid, text: `Saved!`, type: "success" });
	} catch (err) {
		console.error("updateWatchedEpisode: Failed!", err);
		notify({ id: nid, text: "Failed To Update!", type: "error" });
	}
}

export async function removeWatchedEpisode(watchedItem: Watched, id: number) {
	const nid = notify({ text: `Removing`, type: "loading" });
	try {
		const r = await req.delete<Activity>(`/watched/episode/${id}`);
		watchedItem.watchedEpisodes = watchedItem.watchedEpisodes?.filter(
			(s) => s.id !== id,
		);
		if (r) {
			if (watchedItem.activity && watchedItem.activity?.length > 0) {
				watchedItem.activity.push(r);
			} else {
				watchedItem.activity = [r];
			}
		}
		notify({ id: nid, text: `Removed!`, type: "success" });
	} catch (err) {
		console.error("removeWatchedEpisode: Failed!", err);
		notify({ id: nid, text: "Failed To Remove!", type: "error" });
	}
}
