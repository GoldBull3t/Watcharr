import { describe, it, expect } from "vitest";
import { calculateSeasonProgress } from "./lib";
import type { WatchedStatus } from "@/types";

describe("calculateSeasonProgress", () => {
	it("returns FULLY_FINISHED when all seasons are finished", () => {
		const res = calculateSeasonProgress(
			3,
			[
				{ seasonNumber: 1, status: "FINISHED" as WatchedStatus },
				{ seasonNumber: 2, status: "FINISHED" as WatchedStatus },
				{ seasonNumber: 3, status: "FINISHED" as WatchedStatus },
			],
			"S3",
		);
		expect(res).not.toBeNull();
		expect(res!.progressionState).toBe("FULLY_FINISHED");
		expect(res!.percentage).toBe(100);
		expect(res!.isCaughtUp).toBe(true);
		expect(res!.shortLabel).toBe("S3");
		expect(res!.badgeText).toBe("Completa");
		expect(res!.finishedSeasons).toEqual([1, 2, 3]);
	});

	it("returns CAUGHT_UP_WAITING when prior seasons are finished and next is planned", () => {
		const res = calculateSeasonProgress(
			3,
			[
				{ seasonNumber: 1, status: "FINISHED" as WatchedStatus },
				{ seasonNumber: 2, status: "PLANNED" as WatchedStatus },
			],
			"S1",
		);
		expect(res).not.toBeNull();
		expect(res!.progressionState).toBe("CAUGHT_UP_WAITING");
		expect(res!.isCaughtUp).toBe(true);
		expect(res!.nextUpSeason).toBe(2);
		expect(res!.nextUpStatus).toBe("PLANNED");
		expect(res!.percentage).toBe(33);
		expect(res!.shortLabel).toBe("S1");
	});

	it("returns IN_PROGRESS and ignores specials (season 0)", () => {
		const res = calculateSeasonProgress(
			2,
			[
				{ seasonNumber: 0, status: "FINISHED" as WatchedStatus },
				{ seasonNumber: 1, status: "FINISHED" as WatchedStatus },
				{ seasonNumber: 2, status: "WATCHING" as WatchedStatus },
			],
			"S2",
		);
		expect(res).not.toBeNull();
		expect(res!.progressionState).toBe("IN_PROGRESS");
		expect(res!.finishedSeasons).toEqual([1]);
		expect(res!.watchingSeasons).toEqual([2]);
		expect(res!.percentage).toBe(50);
		expect(res!.shortLabel).toBe("S2");
	});
});
