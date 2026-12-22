<script lang="ts">
	import { goto } from "$app/navigation";
	import { APIUrl } from "$lib/constants.js";
	import { AdminApi } from "$lib/api/admin.js";
	import type { MemberDetails, User } from "$lib/system.js";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import MemberDetailsForm from "$lib/components/auth/member-details-form.svelte";
	import MemberIdReveal from "$lib/components/auth/member-id-reveal.svelte";
	import * as Card from "$lib/components/ui/card/index.js";
	import { errorMessage } from "$lib/tools.js";

	const adminApi = new AdminApi(APIUrl);

	let createdUser = $state<User | null>(null);
	let error = $state<string | null>(null);
	let submitting = $state(false);

	const addUser = async (details: MemberDetails) => {
		if (submitting) return;
		submitting = true;
		error = null;
		try {
			createdUser = await adminApi.addUser(details);
		} catch (err) {
			error = errorMessage(err);
		} finally {
			submitting = false;
		}
	};
</script>

<PageHeader
	title="Add a user"
	description="Create an account for someone else."
	backHref="/admin/users/"
	backLabel="Back to users"
/>

<div class="mx-auto max-w-md">
	{#if createdUser !== null}
		<MemberIdReveal
			user={createdUser}
			title="Account created"
			description="Give this member ID to the person. They will sign in with their last name and this member ID."
			continueLabel="Back to users"
			oncontinue={() => goto("/admin/users/")}
		/>
	{:else}
		<Card.Root>
			<Card.Header>
				<Card.Title>Their details</Card.Title>
				<Card.Description>
					Enter the person's first and last name. You will get their member ID on the next screen.
				</Card.Description>
			</Card.Header>
			<Card.Content class="mt-3">
				<MemberDetailsForm
					submitting={submitting}
					submitLabel="Create account"
					{error}
					onsubmit={addUser}
				/>
			</Card.Content>
		</Card.Root>
	{/if}
</div>
