<script>
	import { Theme } from "carbon-components-svelte"
	import Shell from "./Shell.svelte"
  import StochasticOscillator from "./StochasticOscillator.svelte";
  import Tradestate from "./Tradestate.svelte";
	let app = 'Buailaks Trader';
	let theme = "g100"
</script>

<svelte:head>
  <title>Buialaks TRADER</title>
  <link
    rel="stylesheet"
    href="https://unpkg.com/carbon-components-svelte/css/all.css"
  />
</svelte:head>

<Theme {theme}></Theme>

<Shell>
	<StochasticOscillator></StochasticOscillator>
	<Tradestate></Tradestate>
</Shell>
