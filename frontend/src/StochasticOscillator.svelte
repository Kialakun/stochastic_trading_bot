<script>
    import { Chart, LineSeries, CandlestickSeries, PriceLine } from "svelte-lightweight-charts";
    import { ColorType, CrosshairMode } from 'lightweight-charts'
    import { onMount } from "svelte";

    let chartAPI
    let rangeChartAPI
    let rangeSeriesAPI
    let seriesAPI
    let data = []
    let rangeData = []
    let count = 0
    let estimatesChart = {
        api: null,
        ukf1: [],
        ukf2: [],
        ukf3: [],
        v1: [],
        v2: [],
        v3: []
    }

    onMount(() => watch())

    async function watchEstimates() {
        console.log("watching for changes...")
        const resp = await fetch("http://localhost:8081/stream/history")
        const reader = resp.body.pipeThrough(new TextDecoderStream()).getReader();

        while (true) {
            const {value, done} = await reader.read();
            if (done) break;
            let d = null;
            try {
                d = JSON.parse(value)
            } catch(e) {
                console.log(e)
                continue
            }
            if (d.hasOwnProperty('UKF1') && d.hasOwnProperty('UKF2')) {
                console.log({UKF1: d.UKF1, UKF2: d.UKF2, UKF3: d.UKF3})
                const t = UKF1.Timestamp
                if (count === 0) {
                    estimatesChart.ukf1.setData([{time: t/1000, value: d.UKF1.X[0][0]}])
                    estimatesChart.ukf2.setData([{time: t/1000, value: d.UKF2.X[0][0]}])
                    estimatesChart.ukf3.setData([{time: t/1000, value: d.UKF3.X[0][0]}])
                    estimatesChart.v1.setData([{time: t/1000, value: d.UKF1.X[1][0]}])
                    estimatesChart.v2.setData([{time: t/1000, value: d.UKF2.X[1][0]}])
                    estimatesChart.v3.setData([{time: t/1000, value: d.UKF3.X[1][0]}])
                } else {
                    estimatesChart.ukf1.update({time: t/1000, value: d.UKF1.X[0][0]})
                    estimatesChart.ukf2.update({time: t/1000, value: d.UKF2.X[0][0]})
                    estimatesChart.ukf3.update({time: t/1000, value: d.UKF3.X[0][0]})
                    estimatesChart.v1.update({time: t/1000, value: d.UKF1.X[1][0]})
                    estimatesChart.v2.update({time: t/1000, value: d.UKF2.X[1][0]})
                    estimatesChart.v3.update({time: t/1000, value: d.UKF3.X[1][0]})
                }
                count++
            } else {
                console.log(d)
            }
        }
    }

    async function watchStochastics() {
        console.log("watching for changes...")
        const resp = await fetch("http://localhost:8081/stream")
        const reader = resp.body.pipeThrough(new TextDecoderStream()).getReader();

        while (true) {
            const {value, done} = await reader.read();
            if (done) break;
            let d = null;
            try {
                d = JSON.parse(value)
            } catch(e) {
                console.log(e)
                continue
            }
            if (d.hasOwnProperty('Timestamp') && d.hasOwnProperty('Stochastics')) {
                console.log({time: d.Timestamp/1000, value: d.Stochastics, range: d.Range})
                if (count === 0) {
                    seriesAPI.setData([{time: d.Timestamp/1000, value: d.Stochastics}])
                } else {
                    seriesAPI.update({time: d.Timestamp/1000, value: d.Stochastics})
                }
                count++
            } else {
                console.log(d)
            }
        }
    }

    const options = {
        width: 1000,
        height: 400,
        layout: {
            background: {
                type: ColorType.Solid,
                color: '#000000',
            },
            textColor: 'rgba(255, 255, 255, 0.9)',
        },
        grid: {
            vertLines: {
                color: 'rgba(197, 203, 206, 0.5)',
            },
            horzLines: {
                color: 'rgba(197, 203, 206, 0.5)',
            },
        },
        crosshair: {
            mode: CrosshairMode.Normal,
        },
        rightPriceScale: {
            borderColor: 'rgba(197, 203, 206, 0.8)',
        },
        timeScale: {
            borderColor: 'rgba(197, 203, 206, 0.8)',
            timeVisible: true,
        },
    }
</script>
    <Chart {...options} ref={(ref) => rangeChartAPI = ref}>
        <CandlestickSeries data={rangeData} reactive={true} ref={ref => rangeSeriesAPI = ref}></CandlestickSeries>
    </Chart>
    <Chart {...options} ref={(ref) => chartAPI = ref}>
        <LineSeries data={data} reactive={true} ref={ref => seriesAPI = ref}>
            <PriceLine
                title="Over Bought"
                price={0.8}
            />
            <PriceLine
                title="Over Sold"
                price={0.2}
            />
        </LineSeries>
    </Chart>
<style>

</style>
