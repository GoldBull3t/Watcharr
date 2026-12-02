import { describe, it, expect } from "vitest";
import { generateIcsContent } from "./icsExport";
import type { CalendarEvent } from "@/types";

describe("icsExport", () => {
	it("generates valid VCALENDAR with VEVENT entries for movies and TV episodes", () => {
		const events: CalendarEvent[] = [
			{
				id: "tv-1-s2e3",
				mediaId: 100,
				mediaType: "tv",
				title: "Severance",
				releaseDate: "2026-01-31",
				inLibrary: true,
				seasonNumber: 2,
				episodeNumber: 3,
				episodeName: "Who Is Alive?",
				overview: "Mark investigates, with a twist; Helly returns.",
			},
			{
				id: "movie-2",
				mediaId: 200,
				mediaType: "movie",
				title: "Dune: Part Three",
				releaseDate: "2026-12-18",
				inLibrary: false,
			},
		];

		const ics = generateIcsContent(events);
		expect(ics).toContain("BEGIN:VCALENDAR");
		expect(ics).toContain("END:VCALENDAR");
		expect(ics).toContain("DTSTART;VALUE=DATE:20260131");
		expect(ics).toContain("DTEND;VALUE=DATE:20260201");
		expect(ics).toContain("SUMMARY:Severance S02E03 - Who Is Alive?");
		expect(ics).toContain(
			"DESCRIPTION:Mark investigates\\, with a twist\\; Helly returns.",
		);
		expect(ics).toContain("DTSTART;VALUE=DATE:20261218");
		expect(ics).toContain("DTEND;VALUE=DATE:20261219");
		expect(ics).toContain("SUMMARY:Dune: Part Three");
	});

	it("skips events without releaseDate", () => {
		const events: CalendarEvent[] = [
			{
				id: "no-date",
				mediaId: 1,
				mediaType: "movie",
				title: "Untitled",
				releaseDate: "",
				inLibrary: false,
			},
		];
		const ics = generateIcsContent(events);
		expect(ics).not.toContain("BEGIN:VEVENT");
	});
});
