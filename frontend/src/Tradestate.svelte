<script>
import {Button, TextInput, Toggle} from "carbon-components-svelte"
import { onMount } from "svelte";

const baseUrl = "http://localhost:8081/update/trade"
const url = "http://localhost:8081"
let buyTargetPrice
let sellTargetPrice
let stochasticWindowMax
let piprange
let sweeppips
let supportStopPrice = null
let resistanceStopPrice = null
let tradestate = {
	PositionOpened: false,
	PositionPrice: null,
	PositionID: null,
	OrderID: null,
	AllowBUY: false,
	AllowSELL: false,
	AllowCloseTrades: false,
	AllowOpenTrades: false,
	TradeVolume: 1000,
	TradeRelativeStopLoss: 10000,
	TradeTargetPrice: 0,
	Tradeside: null,
	TradeStopLossPrice: 0,
	TradeRelativeTakeProfit: 10000,
	CheckFractals: false,
}

onMount(() => {
	GetTradestate()
	setInterval(() => GetTradestate(), 10*1000)
})

async function GetTradestate() {
	const resp = await fetch("http://localhost:8081/tradestate")
	const data = await resp.json()
	tradestate = data.tradestate
	sellTargetPrice = data.sell_target_price
	buyTargetPrice = data.buy_target_price
	stochasticWindowMax = data.stochastic_price_window_max
	piprange = data.piprange
	sweeppips = data.sweep_pips
	supportStopPrice = data.support_stop_price
	resistanceStopPrice = data.resistance_stop_price
}

async function CancelAllOrders() {
	const resp = await fetch("http://localhost:8081/tradestate/cancelallorders", {
		method: "POST"
	})
	const data = await resp.json()
	console.log(data)
}

async function UpdateTradestate(url) {
	const resp = await fetch(url, {
		method: "POST",
	})
	const data = await resp.json()
	if (data.type === "tradestate") {
		tradestate = data.tradestate
	}
	console.log("updated successfully")
}
</script>

<div class="orders-grid-container">
	<div><h1>{(tradestate.PositionOpened) ? "OPENED" : "NONE"}</h1><p>Trade</p></div>
	<div><h1>{tradestate.Tradeside}</h1>Tradeside</div>
	<div><h1>{tradestate.PositionID}</h1>PID</div>
	<div><h1>{tradestate.OrderID}</h1>OID</div>
	<div><h1>{tradestate.PositionPrice/100000}</h1><p>Entry Price</p></div>
	<div><h1>{buyTargetPrice}</h1>Support Target Price</div>
	<div><h1>{supportStopPrice/100000}</h1>Support Stop Price</div>
	<div><h1>{sellTargetPrice}</h1>Resistance Target Price</div>
	<div><h1>{resistanceStopPrice/100000}</h1>Resistance Stop Price</div>
</div>
<div class="grid-container">
	<TextInput on:change={() => UpdateTradestate(url+"/update/trade/sweeppips?v="+sweeppips)} bind:value={sweeppips} labelText="Sweep Pips"></TextInput>
	<TextInput on:change={() => UpdateTradestate(url+"/update/piprange?v="+piprange)} bind:value={piprange} labelText="Piprange"></TextInput>
	<TextInput on:change={() => UpdateTradestate(url+"/update/stochastic/windowmax?v="+stochasticWindowMax)} bind:value={stochasticWindowMax} labelText="Stochastic Window Max"></TextInput>
	<TextInput on:change={() => UpdateTradestate(baseUrl+"/sltp/stoploss?v="+tradestate.TradeRelativeStopLoss)} bind:value={tradestate.TradeRelativeStopLoss} labelText="Relative Stop Loss"></TextInput>
	<TextInput on:change={() => UpdateTradestate(baseUrl+"/sltp/takeprofit?v="+tradestate.TradeRelativeTakeProfit)} bind:value={tradestate.TradeRelativeTakeProfit} labelText="Relative Take Profit"></TextInput>
	<TextInput on:change={() => UpdateTradestate(baseUrl+"/volume?v="+tradestate.TradeVolume)} bind:value={tradestate.TradeVolume} labelText="Trade Volume" ></TextInput>
	<Toggle bind:toggled={tradestate.CheckSweep} on:change={() => UpdateTradestate(baseUrl+"/operation/checksweep?v="+tradestate.CheckSweep)} labelText="Check Sweep"></Toggle>
	<Toggle bind:toggled={tradestate.CheckFractals} on:change={() => UpdateTradestate(baseUrl+"/operation/checkfractals?v="+tradestate.CheckFractals)} labelText="Check Fractals"></Toggle>
	<Toggle bind:toggled={tradestate.AllowBUY} on:change={() => UpdateTradestate(baseUrl+"/operation/buy?v="+tradestate.AllowBUY)} labelText="Allow BUY"></Toggle>
	<Toggle bind:toggled={tradestate.AllowSELL} on:change={() => UpdateTradestate(baseUrl+"/operation/sell?v="+tradestate.AllowSELL)} labelText="Allow SELL"></Toggle>
	<Toggle bind:toggled={tradestate.AllowCloseTrades} on:change={() => UpdateTradestate(baseUrl+"/operation/close?v="+tradestate.AllowCloseTrades)} labelText="Allow Close Trades"></Toggle>
	<Toggle bind:toggled={tradestate.AllowOpenTrades} on:change={() => UpdateTradestate(baseUrl+"/operation/open?v="+tradestate.AllowOpenTrades)} labelText="Allow Open Trades"></Toggle>
	<Button kind="danger" disabled={tradestate.OrderID === 0} on:click={() => CancelAllOrders()} >Cancel All Orders</Button>
	<Button kind="danger" disabled={tradestate.PositionID === 0} on:click={() => UpdateTradestate(url+"/tradestate/closeallpositions")} >Close All Positions</Button>
	<Button kind="secondary" on:click={() => UpdateTradestate(url+"/tradestate/reset")} >Reset Tradestate</Button>
	<Button kind="secondary" on:click={() => UpdateTradestate(url+"/targets/buy/reset")} >Reset Support</Button>
	<Button kind="secondary" on:click={() => UpdateTradestate(url+"/targets/sell/reset")} >Reset Resistance</Button>
</div>

<style>
	.orders-grid-container {
		display: grid;
		grid-template-columns: auto auto auto auto;
		gap: 50px;
		margin-bottom: 20px;
		margin-top: 20px;
	}
	.grid-container {
		display: grid;
		grid-template-columns: auto auto auto auto;
		gap: 20px;
	}
</style>

