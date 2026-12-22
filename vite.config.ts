import tailwindcss from "@tailwindcss/vite";
import { sveltekit } from "@sveltejs/kit/vite";
import { defineConfig } from "vite";

const config: import("vite").UserConfig = {
	plugins: [
		// Keep tailwindcss() before sveltekit(). @tailwindcss/vite scans the raw
		// source of each module it sees. If it runs after vite-plugin-svelte it
		// scans compiled Svelte JS, where static class attributes are HTML-escaped
		// ("&" becomes "&amp;"). That makes Tailwind generate invalid CSS (e.g.
		// "&amp;>svg" rules), which Vite's PostCSS step rejects in dev with
		// "Unknown word". With Tailwind first, it scans raw .svelte files instead.
		tailwindcss(),
		sveltekit(),
	],
};

export default config;
