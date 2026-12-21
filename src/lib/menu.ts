import z from "zod";
import { DateTime } from "luxon";
import { formatMenuDate } from "./tools";

export const Menu = z.object({
	id: z.number(),
	name: z.string(),
	date: z.string(),
});
export type Menu = z.infer<typeof Menu>;

export const MenuItem = z.object({
	id: z.number(),
	name: z.string(),
	description: z.string(),
	section: z.optional(z.string()),
});
export type MenuItem = z.infer<typeof MenuItem>;

export const menuSections = ["mains", "appetizers", "desserts"] as const;
export type MenuSection = (typeof menuSections)[number];

export const itemsToSections = (items: Array<MenuItem>): Map<string, Array<MenuItem>> => {
	const sections = new Map<string, Array<MenuItem>>();

	items.forEach((menuItem) => {
		const rawSection = menuItem.section ?? "mains";
		const sectionName = rawSection.charAt(0).toUpperCase() + rawSection.slice(1);
		const existing = sections.get(sectionName);

		if (existing) {
			existing.push(menuItem);
		} else {
			sections.set(sectionName, [menuItem]);
		}
	});

	return sections;
};

export const relativeMenuDate = (date: Date): string => {
	const relative = DateTime.fromJSDate(date).toRelativeCalendar();
	return relative ?? formatMenuDate(date);
};
