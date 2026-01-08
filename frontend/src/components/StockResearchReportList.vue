<script setup>
import {computed, h, onBeforeMount, ref} from 'vue'
import {GetStockList, StockResearchReport} from "../../wailsjs/go/main/App";
import {ArrowDownOutline, CaretDown, CaretUp, PulseOutline, Refresh, RefreshCircleSharp,} from "@vicons/ionicons5";

import KLineChart from "./KLineChart.vue";
import MoneyTrend from "./moneyTrend.vue";
import {NText, NTag, NPopover, NIcon, NFlex, useMessage} from "naive-ui";
import {BrowserOpenURL} from "../../wailsjs/runtime";

const {stockCode}=defineProps(
    {
      stockCode: {
        type: String,
        default: ''
      }
    }
)

const message=useMessage()
const list  = ref([])

const options =  ref([])

function getStockResearchReport(value) {
  StockResearchReport(value).then(result => {
    //console.log(result)
    list.value = result
  })
}

onBeforeMount(()=>{
  getStockResearchReport(stockCode);
})

function ratingChangeName(ratingChange){
  if(ratingChange===0){
    return '调高'
  }else if(ratingChange===1){
    return '调低'
  }else if(ratingChange===2){
    return '首次'
  }else if(ratingChange===3){
    return '维持'
  }else if (ratingChange===4){
    return '无变化'
  }else{
    return ''
  }
}
function getmMarketCode(market,code) {
  if(market==="SHENZHEN"){
    return "sz"+code
  }else if(market==="SHANGHAI"){
    return "sh"+code
  }else if(market==="BEIJING"){
    return "bj"+code
  }else if(market==="HONGKONG"){
    return "hk"+code
  }else{
    return code
  }
}
function openWin(code) {
  BrowserOpenURL("https://pdf.dfcfw.com/pdf/H3_"+code+"_1.pdf?1749744888000.pdf")
}

function findStockList(query){
  if (query){
    GetStockList(query).then(result => {
      options.value=result.map(item => {
        return {
          label: item.name+" - "+item.ts_code,
          value: item.ts_code
        }
      })
    })
  }else{
    getStockResearchReport('')
  }
}
function handleSearch(value) {
  getStockResearchReport(value)
}

const columns = computed(() => [
  {
    title: '名称',
    key: 'stockName',
    width: 100,
    render: (row) => h(NPopover, { trigger: 'hover', placement: 'right' }, {
      trigger: () => h(NTag, { type: 'info', bordered: false, title: row.stockCode }, { default: () => row.stockName }),
      default: () => h(KLineChart, {
        style: 'width: 800px',
        code: getmMarketCode(row.market, row.stockCode),
        chartHeight: 500,
        name: row.stockName,
        kDays: 20,
        darkTheme: true
      })
    })
  },
  {
    title: '行业',
    key: 'indvInduName',
    width: 100,
    render: (row) => h(NTag, { type: 'info', bordered: false }, { default: () => row.indvInduName })
  },
  {
    title: '标题',
    key: 'title',
    width: 300,
    ellipsis: { tooltip: true },
    render: (row) => h('a', { 
      style: 'color: var(--n-text-color); cursor: pointer;',
      onClick: () => openWin(row.infoCode) 
    }, row.title)
  },
  {
    title: '东财评级',
    key: 'emRatingName',
    width: 100,
    render: (row) => h(NText, { type: row.emRatingName === '增持' ? 'error' : 'info' }, { 
      default: () => row.emRatingName 
    })
  },
  {
    title: '评级变动',
    key: 'ratingChange',
    width: 100,
    render: (row) => h(NText, { type: row.ratingChange === 0 ? 'error' : 'info' }, { 
      default: () => ratingChangeName(row.ratingChange) 
    })
  },
  {
    title: '机构评级',
    key: 'sRatingName',
    width: 100
  },
  {
    title: '分析师',
    key: 'researcher',
    width: 120,
    ellipsis: { tooltip: true }
  },
  {
    title: '机构',
    key: 'orgSName',
    width: 120,
    ellipsis: { tooltip: true }
  },
  {
    title: () => h(NFlex, { justify: 'space-between' }, {
      default: () => [
        '日期',
        h(NIcon, { 
          color: '#409EFF', 
          size: 20, 
          component: RefreshCircleSharp,
          style: 'cursor: pointer;',
          onClick: () => getStockResearchReport(stockCode)
        })
      ]
    }),
    key: 'publishDate',
    width: 120,
    render: (row) => row.publishDate.substring(0, 10)
  }
]);
</script>

<template>
  <n-card>
    <n-auto-complete  :options="options" placeholder="请输入A股名称或者代码"  clearable filterable  :on-select="handleSearch" :on-update:value="findStockList"  />
  </n-card>
  <n-data-table 
    :columns="columns" 
    :data="list" 
    :max-height="'calc(100vh - 250px)'"
    striped
    size="small"
    :row-key="(row) => row.infoCode"
  />
</template>

<style scoped>

</style>