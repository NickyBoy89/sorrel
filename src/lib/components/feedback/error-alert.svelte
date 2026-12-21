<script lang="ts">
	import Warning from "phosphor-svelte/lib/Warning";
	import * as Alert from "$lib/components/ui/alert/index.js";
	import { cn } from "$lib/utils.js";

	type Props = {
		message: string;
		title?: string;
		class?: string;
	};

	let { message, title = "Something went wrong", class: className }: Props = $props();
</script>

<Alert.Root variant="destructive" class={cn(className)}>
	<Warning />
	<Alert.Title>{title}</Alert.Title>
	<Alert.Description>{message}</Alert.Description>
</Alert.Root>
