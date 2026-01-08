<script setup lang="ts">
import {computed, h, onBeforeMount, ref} from 'vue'
import {GetStockList, StockNotice} from "../../wailsjs/go/main/App";
import {BrowserOpenURL} from "../../wailsjs/runtime";
import {RefreshCircleSharp} from "@vicons/ionicons5";
import _ from "lodash";
import KLineChart from "./KLineChart.vue";
import MoneyTrend from "./moneyTrend.vue";
import {NText, NTag, NPopover, NIcon, NFlex, useMessage} from "naive-ui";

const {stockCode}=defineProps(
    {
      stockCode: {
        type: String,
        default: ''
      }
    }
)

const list  = ref([])
const options =  ref([])
const message=useMessage()
function getNotice(stockCodes) {
  StockNotice(stockCodes).then(result => {
    console.log(result)
    list.value = result
  })
}

onBeforeMount (()=>{
  //message.info("正在获取数据"+stockCode)
  getNotice(stockCode);
})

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
    getNotice("")
  }
}
function handleSearch(value) {
  getNotice(value)
}
function openWin(code) {
  BrowserOpenURL("https://pdf.dfcfw.com/pdf/H2_"+code+"_1.pdf?1750092081000.pdf")
}
function getTypeColor(name){
  if(name.includes("质押")||name.includes("冻结")||name.includes("解冻")||name.includes("解押")||name.includes("解禁")){
    return "error"
  }
  if(name.includes("异常")||name.includes("减持")||name.includes("增发")||name.includes("重大")){
    return "error"
  }
  if(name.includes("季度报告")||name.includes("年度报告")||name.includes("澄清公告")||name.includes("风险")){
    return "error"
  }
  if(name.includes("终止")||name.includes("复牌")||name.includes("停牌")||name.includes("退市")){
    return "error"
  }
  if(name.includes("破产")||name.includes("清算")){
    return "error"
  }
  if(name.includes("回购")||name.includes("重组")||name.includes("诉讼")||name.includes("仲裁")||name.includes("转让")||name.includes("收购")){
    return "warning"
  }
  if(name.includes("调研")||name.includes("募集")){
    return "warning"
  }

  return "info"

}
function getmMarketCode(market,code) {
  if(market==="0"){
    return "sz"+code
  }else if(market==="1"){
    return "sh"+code
  }else if(market==="2"){
    return "bj"+code
  }else if(market==="3"){
    return "hk"+code
  }else{
    return code
  }
}

const columns = computed(() => [
  {
    title: '股票代码',
    key: 'stockCode',
    width: 100,
    render: (row) => h(NPopover, { trigger: 'hover', placement: 'right' }, {
      trigger: () => h(NTag, { type: 'info', bordered: false }, { 
        default: () => row.codes[0].stock_code 
      }),
      default: () => h(MoneyTrend, {
        style: 'width: 800px',
        code: getmMarketCode(row.codes[0].market_code, row.codes[0].stock_code),
        name: row.codes[0].short_name,
        days: 360,
        darkTheme: true,
        chartHeight: 500
      })
    })
  },
  {
    title: '股票名称',
    key: 'stockName',
    width: 100,
    render: (row) => h(NPopover, { trigger: 'hover', placement: 'right' }, {
      trigger: () => h(NTag, { type: 'info', bordered: false }, { 
        default: () => row.codes[0].short_name 
      }),
      default: () => h(KLineChart, {
        style: 'width: 800px',
        code: getmMarketCode(row.codes[0].market_code, row.codes[0].stock_code),
        chartHeight: 500,
        name: row.codes[0].short_name,
        kDays: 20,
        darkTheme: true
      })
    })
  },
  {
    title: '公告标题',
    key: 'title',
    width: 300,
    ellipsis: { tooltip: true },
    render: (row) => h('a', { 
      style: 'cursor: pointer;',
      onClick: () => openWin(row.art_code) 
    }, [
      h(NText, { type: getTypeColor(row.columns[0].column_name) }, { default: () => row.title })
    ])
  },
  {
    title: '公告类型',
    key: 'columnName',
    width: 120,
    render: (row) => h(NText, { type: getTypeColor(row.columns[0].column_name) }, { 
      default: () => row.columns[0].column_name 
    })
  },
  {
    title: '公告日期',
    key: 'notice_date',
    width: 120,
    render: (row) => h(NTag, { type: 'info' }, { default: () => row.notice_date.substring(0, 10) })
  },
  {
    title: () => h(NFlex, {}, {
      default: () => [
        '数据更新时间',
        h(NIcon, { 
          color: '#409EFF', 
          size: 20, 
          component: RefreshCircleSharp,
          style: 'cursor: pointer;',
          onClick: () => getNotice('')
        })
      ]
    }),
    key: 'display_time',
    width: 150,
    render: (row) => h(NTag, { type: 'info' }, { default: () => row.display_time.substring(0, 19) })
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
    :row-key="(row) => row.art_code"
  />
</template>

<style scoped>

</style>