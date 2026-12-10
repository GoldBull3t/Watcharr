import { describe, it, expect } from "vitest";
import { en } from "./locales/en";
import { pt } from "./locales/pt";

function extractPlaceholders(str: string): string[] {
	const matches = str.match(/\{[a-zA-Z0-9_]+\}/g);
	return matches ? matches.sort() : [];
}

describe("i18n locale parity", () => {
	it("en and pt have the exact same translation keys", () => {
		const enKeys = Object.keys(en).sort();
		const ptKeys = Object.keys(pt).sort();
		expect(ptKeys).toEqual(enKeys);
	});

	it("all translation values are non-empty strings", () => {
		for (const [k, v] of Object.entries(en)) {
			expect(v.trim().length, `en["${k}"] should not be empty`).toBeGreaterThan(
				0,
			);
		}
		for (const [k, v] of Object.entries(pt)) {
			expect(v.trim().length, `pt["${k}"] should not be empty`).toBeGreaterThan(
				0,
			);
		}
	});

	it("en and pt preserve identical interpolation placeholders", () => {
		for (const key of Object.keys(en) as (keyof typeof en)[]) {
			const enPlaceholders = extractPlaceholders(en[key]);
			const ptPlaceholders = extractPlaceholders(pt[key]);
			expect(ptPlaceholders, `Placeholder mismatch for key "${key}"`).toEqual(
				enPlaceholders,
			);
		}
	});
});
