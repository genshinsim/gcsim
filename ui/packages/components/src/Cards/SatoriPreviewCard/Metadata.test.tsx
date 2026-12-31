import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Metadata } from "./Metadata";

describe("DPS on shared previews", () => {
	const data = {
		schema_version: {},
		statistics: {
			dps: { mean: 750 },
			target_dps: { 0: {}, 1: {} },
			iterations: 100,
			warnings: { target_overlap: true },
		},
	};

	it("hides DPS when burst energy is ignored, keeping the other badges", () => {
		render(
			<Metadata
				data={{
					...data,
					simulator_settings: { ignore_burst_energy: true },
				}}
			/>,
		);
		expect(screen.queryByText("dps/target")).toBeNull();
		expect(screen.queryByText("375")).toBeNull();
		expect(screen.getByText("warnings")).toBeInTheDocument();
		expect(screen.getByText("iterations")).toBeInTheDocument();
	});

	it.each([false, undefined])(
		"shows DPS with ignore_burst_energy=%s",
		(flag) => {
			render(
				<Metadata
					data={{ ...data, simulator_settings: { ignore_burst_energy: flag } }}
				/>,
			);
			expect(screen.getByText("dps/target")).toBeInTheDocument();
			expect(screen.getByText("375")).toBeInTheDocument();
		},
	);
});
