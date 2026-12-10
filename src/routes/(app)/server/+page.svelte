<script lang="ts">
	import { onMount } from "svelte";
	import { goto } from "$app/navigation";
	import { resolve } from "$app/paths";
	import Spinner from "@/lib/Spinner.svelte";

	onMount(() => {
		goto(`${resolve("/profile")}?tab=server`, { replaceState: true });
	});
</script>

<svelte:head>
	<title>Server Settings - Watcharr</title>
</svelte:head>

<div class="redirect-wrap">
	<Spinner />
</div>

<style lang="scss">
	.redirect-wrap {
		display: flex;
		justify-content: center;
		align-items: center;
		min-height: 40vh;
	}
</style>
