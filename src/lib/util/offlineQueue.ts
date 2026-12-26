import { req } from "./api";
import { notify } from "./notify";
import { t } from "@/lib/i18n";

const QUEUE_KEY = "watcharr_offline_queue";
const MAX_RETRY_ATTEMPTS = 3;

export interface QueuedMutation {
	id: string;
	method: "post" | "put" | "delete";
	url: string;
	body?: unknown;
	timestamp: number;
	attempts?: number;
}

function isPermanentHttpError(err: unknown): boolean {
	if (!err || typeof err !== "object") return false;
	const status = (err as { status?: number; statusCode?: number }).status ??
		(err as { statusCode?: number }).statusCode;
	if (typeof status === "number") {
		return status >= 400 && status < 500 && status !== 408 && status !== 429;
	}
	return false;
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
		} catch (err) {
			const attempts = (item.attempts ?? 0) + 1;
			if (isPermanentHttpError(err) || attempts >= MAX_RETRY_ATTEMPTS) {
				console.warn(
					"offlineQueue: Dropping failed mutation after non-retryable error or max retries",
					{ id: item.id, url: item.url, attempts, err },
				);
			} else {
				remaining.push({ ...item, attempts });
			}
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
