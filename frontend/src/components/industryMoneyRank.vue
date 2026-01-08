<script setup>

import {CaretDown, CaretUp, RefreshCircleOutline} from "@vicons/ionicons5";
import {NText, NTag, NButton, NPopover, NIcon, useMessage} from "naive-ui";
import {computed, h, onBeforeUnmount, onMounted, onUnmounted, ref} from "vue";
import {GetIndustryMoneyRankSina} from "../../wailsjs/go/main/App";
import KLineChart from "./KLineChart.vue";

const props = defineProps({
  headerTitle: {
    type: String,
    default: '行业资金排名(净流入)'
  },
  fenlei: {
    type: String,
    default: '0'
  },
  sort: {
    type: String,
    default: 'netamount'
  },
})
const message = useMessage()
const dataList= ref([])
const sort = ref(props.sort)
const fenlei= ref(props.fenlei)

const interval = ref(null)
onMounted(()=>{
  sort.value=props.sort
  fenlei.value=props.fenlei
  GetRankData()
  interval.value=setInterval(()=>{
    GetRankData()
  },1000*60)
})
onBeforeUnmount(()=>{
  clearInterval(interval.value)
})
function GetRankData(){
  message.loading("正在刷新数据...")
  GetIndustryMoneyRankSina(fenlei.value,sort.value).then(result => {
    if(result.length>0){
      dataList.value = result
      //console.log(result)
    }
  })
}

const columns = computed(() => [
  {
    title: '板块名称',
    key: 'name',
    width: 120,
    render: (row) => h(NTag, { bordered: false, type: 'info' }, { default: () => row.name })
  },
  {
    title: '涨跌幅',
    key: 'avg_changeratio',
    width: 100,
    render: (row) => h(NText, { type: row.avg_changeratio > 0 ? 'error' : 'success' }, { 
      default: () => (row.avg_changeratio * 100).toFixed(2) + '%' 
    })
  },
  {
    title: '流入资金/万',
    key: 'inamount',
    width: 120,
    render: (row) => h(NText, { type: 'info' }, { default: () => (row.inamount / 10000).toFixed(2) })
  },
  {
    title: '流出资金/万',
    key: 'outamount',
    width: 120,
    render: (row) => h(NText, { type: 'info' }, { default: () => (row.outamount / 10000).toFixed(2) })
  },
  {
    title: () => h('div', {}, [
      '净流入/万',
      h(NIcon, {}, { default: () => sort.value === '0' ? h(CaretDown) : h(CaretUp) })
    ]),
    key: 'netamount',
    width: 120,
    render: (row) => h(NText, { type: row.netamount > 0 ? 'error' : 'success' }, { 
      default: () => (row.netamount / 10000).toFixed(2) 
    })
  },
  {
    title: '净流入率',
    key: 'ratioamount',
    width: 100,
    render: (row) => h(NText, { type: row.ratioamount > 0 ? 'error' : 'success' }, { 
      default: () => (row.ratioamount * 100).toFixed(2) + '%' 
    })
  },
  {
    title: '领涨股',
    key: 'ts_name',
    width: 120,
    render: (row) => h(NPopover, { trigger: 'hover', placement: 'right' }, {
      trigger: () => h(NButton, { 
        tag: 'a', 
        text: true, 
        type: row.ts_changeratio > 0 ? 'error' : 'success',
        bordered: false 
      }, { default: () => row.ts_name }),
      default: () => h(KLineChart, {
        style: 'width: 800px',
        code: row.ts_symbol,
        chartHeight: 500,
        name: row.ts_name,
        kDays: 20,
        darkTheme: true
      })
    })
  },
  {
    title: '涨跌幅',
    key: 'ts_changeratio',
    width: 100,
    render: (row) => h(NText, { type: row.ts_changeratio > 0 ? 'error' : 'success' }, { 
      default: () => (row.ts_changeratio * 100).toFixed(2) + '%' 
    })
  },
  {
    title: '最新价',
    key: 'ts_trade',
    width: 100,
    render: (row) => h(NText, { type: 'info' }, { default: () => row.ts_trade })
  },
  {
    title: '净流入率',
    key: 'ts_ratioamount',
    width: 100,
    render: (row) => h(NText, { type: row.ts_ratioamount > 0 ? 'error' : 'success' }, { 
      default: () => (row.ts_ratioamount * 100).toFixed(2) + '%' 
    })
  }
]);
</script>

<template>
  <n-data-table 
    :columns="columns" 
    :data="dataList" 
    :max-height="'calc(100vh - 300px)'"
    striped
    size="small"
    :row-key="(row) => row.category"
  />
</template>

<style scoped>

</style>