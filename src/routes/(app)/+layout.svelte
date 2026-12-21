<script lang="ts">
	import { goto } from "$app/navigation";
	import { onMount } from "svelte";
	import { handleSubscribe, isSubscriptionValid } from "$lib/notificationManager";
	import AppShell from "$lib/components/layout/app-shell.svelte";

	let { children } = $props();

	onMount(() => {
		const userId = localStorage.getItem("userId");
		if (userId === null) {
			void goto("/login/");
			return;
		}

		const parsedUserId = Number.parseInt(userId);

		void (async () => {
			try {
				const isValid = await isSubscriptionValid();
				if (!isValid) {
					await handleSubscribe(parsedUserId);
				}
			} catch (error) {
				console.error("Notification setup failed", error);
			}
		})();
	});
</script>

<AppShell>
	{@render children()}
</AppShell>
