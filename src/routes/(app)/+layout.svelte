<script lang="ts">
	import { goto } from "$app/navigation";
	import { onMount } from "svelte";
	import { APIUrl } from "$lib/constants.js";
	import { ApiError } from "$lib/api/index.js";
	import { AuthApi } from "$lib/api/auth.js";
	import { handleSubscribe, isSubscriptionValid } from "$lib/notificationManager";
	import { clearSession, getStoredMemberId, hasSession } from "$lib/session.js";
	import AppShell from "$lib/components/layout/app-shell.svelte";

	let { children } = $props();

	const authApi = new AuthApi(APIUrl);

	onMount(() => {
		const memberId = getStoredMemberId();
		if (!hasSession() || memberId === null) {
			void goto("/login/");
			return;
		}

		void (async () => {
			try {
				const user = await authApi.me();
				if (user.enrollment_status !== "active") {
					clearSession();
					void goto("/login/");
					return;
				}
			} catch (error) {
				if (error instanceof ApiError && (error.status === 401 || error.status === 403)) {
					clearSession();
					void goto("/login/");
					return;
				}
				console.error("Could not check your session", error);
			}

			try {
				const isValid = await isSubscriptionValid();
				if (!isValid) {
					await handleSubscribe(memberId);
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
