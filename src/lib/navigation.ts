import type { Component } from "svelte";
import House from "phosphor-svelte/lib/House";
import List from "phosphor-svelte/lib/List";
import Oven from "phosphor-svelte/lib/Oven";
import User from "phosphor-svelte/lib/User";

export type NavItem = {
	href: string;
	label: string;
	icon: Component;
};

export const navItems: readonly NavItem[] = [
	{ href: "/", label: "Home", icon: House },
	{ href: "/recipes/", label: "Recipes", icon: Oven },
	{ href: "/grocery_lists/", label: "Groceries", icon: List },
	{ href: "/profile/", label: "Profile", icon: User },
];

const normalizePath = (path: string): string =>
	path.length > 1 && path.endsWith("/") ? path.slice(0, -1) : path;

export const isActivePath = (pathname: string, href: string): boolean => {
	const current = normalizePath(pathname);
	const target = normalizePath(href);

	if (target === "/") {
		return current === "/";
	}

	return current === target || current.startsWith(`${target}/`);
};
