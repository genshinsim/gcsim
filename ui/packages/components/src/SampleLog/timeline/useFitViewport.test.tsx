import { render } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { useFitViewport } from "./useFitViewport";

function Timeline() {
	return <div ref={useFitViewport()} data-testid="timeline" />;
}

afterEach(() => {
	vi.unstubAllGlobals();
});

it("reclaims the space of a dismissed warning above the sample tab", () => {
	const observers = new Map<Element, () => void>();
	vi.stubGlobal(
		"ResizeObserver",
		class {
			constructor(private resize: () => void) {}
			observe(target: Element) {
				observers.set(target, this.resize);
			}
			disconnect() {
				observers.clear();
			}
		},
	);

	const { getByTestId } = render(
		<div data-testid="page" style={{ overflowY: "auto" }}>
			<div data-testid="warnings" />
			<nav>Tabs</nav>
			<div>
				<Timeline />
			</div>
		</div>,
	);
	const page = getByTestId("page");
	const timeline = getByTestId("timeline");
	let top = 140;
	vi.spyOn(timeline, "getBoundingClientRect").mockImplementation(
		() => new DOMRect(0, top),
	);
	Object.defineProperty(timeline, "offsetHeight", {
		get: () => Number.parseInt(timeline.style.height, 10),
	});
	Object.defineProperties(page, {
		clientHeight: { value: 800 },
		scrollHeight: { get: () => top + timeline.offsetHeight + 20 },
	});
	window.dispatchEvent(new Event("resize"));
	expect(timeline.style.height).toBe("640px");

	top = 60;
	observers.get(getByTestId("warnings"))?.();
	expect(timeline.style.height).toBe("720px");
});
