import type { model } from "@gcsim/types";

export function artifactSetNames(sets: model.Character["sets"]): string[] {
	if (!sets) return [];
	const names = Object.keys(sets);
	const fourPiece = names.find((name) => sets[name] >= 4);
	return fourPiece ? [fourPiece] : names;
}
