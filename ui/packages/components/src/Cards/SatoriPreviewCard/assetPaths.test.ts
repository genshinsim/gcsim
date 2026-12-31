import { describe, expect, it } from "vitest";
import { enumerateAssetPaths } from "./assetPaths";

describe("artifact icons on the share card", () => {
	function flowers(sets: Record<string, number>) {
		return enumerateAssetPaths({
			character_details: [{ name: "sucrose", sets }],
		}).filter((path) => path.startsWith("artifacts/"));
	}

	it("uses only the four-piece set, regardless of the off-piece's position", () => {
		const expected = ["artifacts/viridescentvenerer_flower.png"];
		expect(flowers({ instructor: 1, viridescentvenerer: 4 })).toEqual(expected);
		expect(flowers({ viridescentvenerer: 4, instructor: 1 })).toEqual(expected);
	});

	it("keeps both icons for two two-piece sets", () => {
		expect(flowers({ instructor: 2, wandererstroupe: 2 })).toEqual([
			"artifacts/instructor_flower.png",
			"artifacts/wandererstroupe_flower.png",
		]);
	});
});
