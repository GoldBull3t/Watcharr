import { req } from "./api";
import { notify } from "./notify";
import { t } from "@/lib/i18n";

const QUEUE_KEY = "watcharr_offline_queue";

export interface QueuedMutation {
	id: string;
	method: "post" | "put" | "delete";
	url: string;
	body?: unknown;
	timestamp: number;
}

export function getOfflineQueue(): QueuedMutation[] {
	if (typeof localStorage === "undefined") return [];
	try {
		const raw = localStorage.getItem(QUEUE_KEY);
		return raw ? JSON.parse(raw) : [];
	} catch {
		return [];
	}
}

function saveOfflineQueue(items: QueuedMutation[]) {
	if (typeof localStorage === "undefined") return;
	try {
		if (items.length === 0) {
			localStorage.removeItem(QUEUE_KEY);
		} else {
			localStorage.setItem(QUEUE_KEY, JSON.stringify(items));
		}
	} catch {
		// ignore storage quota errors
	}
}

export function enqueueOfflineMutation(
	method: "post" | "put" | "delete",
	url: string,
	body?: unknown,
) {
	const items = getOfflineQueue();
	items.push({
		id: `${Date.now()}-${Math.random().toString(36).slice(2, 7)}`,
		method,
		url,
		body,
		timestamp: Date.now(),
	});
	saveOfflineQueue(items);
	notify({ type: "info", text: t("offline.queued") });
}

export async function flushOfflineQueue(): Promise<number> {
	if (typeof navigator !== "undefined" && !navigator.onLine) return 0;
	const items = getOfflineQueue();
	if (items.length === 0) return 0;

	const remaining: QueuedMutation[] = [];
	let syncedCount = 0;

	for (const item of items) {
		try {
			if (item.method === "post") {
				await req.post(item.url, item.body);
			} else if (item.method === "put") {
				await req.put(item.url, item.body);
			} else if (item.method === "delete") {
				await req.delete(item.url);
			}
			syncedCount++;
		} catch {
			remaining.push(item);
		}
	}

	saveOfflineQueue(remaining);
	if (syncedCount > 0) {
		notify({
			type: "success",
			text: t("offline.synced", { count: syncedCount }),
		});
	}
	return syncedCount;
}
