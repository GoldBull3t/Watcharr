import type { CalendarEvent } from "@/types";

function escapeIcsText(val: string): string {
	return val
		.replace(/\\/g, "\\\\")
		.replace(/\r?\n/g, "\\n")
		.replace(/,/g, "\\,")
		.replace(/;/g, "\\;");
}

function formatIcsDate(dateStr: string): string {
	return dateStr.replace(/-/g, "");
}

function nextDayIcsDate(dateStr: string): string {
	const parts = dateStr.split("-").map(Number);
	if (parts.length !== 3 || parts.some((n) => isNaN(n))) {
		return formatIcsDate(dateStr);
	}
	const d = new Date(Date.UTC(parts[0], parts[1] - 1, parts[2] + 1));
	const y = d.getUTCFullYear();
	const m = String(d.getUTCMonth() + 1).padStart(2, "0");
	const day = String(d.getUTCDate()).padStart(2, "0");
	return `${y}${m}${day}`;
}

export function generateIcsContent(events: CalendarEvent[]): string {
	const nowStamp = new Date()
		.toISOString()
		.replace(/[-:]/g, "")
		.replace(/\.\d{3}Z$/, "Z");

	const lines: string[] = [
		"BEGIN:VCALENDAR",
		"VERSION:2.0",
		"PRODID:-//Watcharr//Release Calendar//EN",
		"CALSCALE:GREGORIAN",
		"METHOD:PUBLISH",
	];

	for (const ev of events) {
		if (!ev.releaseDate) continue;
		const dtStart = formatIcsDate(ev.releaseDate);
		const dtEnd = nextDayIcsDate(ev.releaseDate);
		const epSuffix =
			ev.mediaType === "tv" && ev.episodeNumber
				? ` S${String(ev.seasonNumber ?? 1).padStart(2, "0")}E${String(ev.episodeNumber).padStart(2, "0")}${ev.episodeName ? ` - ${ev.episodeName}` : ""}`
				: "";
		const summary = escapeIcsText(`${ev.title}${epSuffix}`);
		const desc = ev.overview ? escapeIcsText(ev.overview) : "";
		const uid = `watcharr-${ev.id}-${dtStart}@watcharr.local`;

		lines.push("BEGIN:VEVENT");
		lines.push(`UID:${uid}`);
		lines.push(`DTSTAMP:${nowStamp}`);
		lines.push(`DTSTART;VALUE=DATE:${dtStart}`);
		lines.push(`DTEND;VALUE=DATE:${dtEnd}`);
		lines.push(`SUMMARY:${summary}`);
		if (desc) {
			lines.push(`DESCRIPTION:${desc}`);
		}
		lines.push("END:VEVENT");
	}

	lines.push("END:VCALENDAR");
	return lines.join("\r\n");
}

export function downloadIcsFile(
	events: CalendarEvent[],
	filename = "watcharr-calendar.ics",
): boolean {
	if (!events || events.length === 0) return false;
	const content = generateIcsContent(events);
	const blob = new Blob([content], { type: "text/calendar;charset=utf-8" });
	const url = URL.createObjectURL(blob);
	const a = document.createElement("a");
	a.href = url;
	a.download = filename;
	document.body.appendChild(a);
	a.click();
	document.body.removeChild(a);
	URL.revokeObjectURL(url);
	return true;
}
