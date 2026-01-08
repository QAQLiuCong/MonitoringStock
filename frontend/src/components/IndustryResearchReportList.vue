<script setup>
import {computed, h, onBeforeMount, ref} from 'vue'
import {GetStockList, IndustryResearchReport,EMDictCode} from "../../wailsjs/go/main/App";
import {ArrowDownOutline, CaretDown, CaretUp, PulseOutline, Refresh, RefreshCircleSharp,} from "@vicons/ionicons5";

import {NText, NTag, NIcon, NFlex, NEllipsis, useMessage} from "naive-ui";
import {BrowserOpenURL} from "../../wailsjs/runtime";

const message=useMessage()
const list  = ref([])

const options =  ref([])

function getIndustryResearchReport(value) {
  message.loading("正在刷新数据...")
  IndustryResearchReport(value).then(result => {
    console.log(result)
    list.value = result
  })
}

onBeforeMount(()=>{
  getIndustryResearchReport('');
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
function openWin(code) {
  BrowserOpenURL("https://pdf.dfcfw.com/pdf/H3_"+code+"_1.pdf?1749744888000.pdf")
}

function EMDictCodeList(keyVal){
  if (keyVal){
    EMDictCode('016').then(result => {
      console.log(result)
        options.value=result.filter((value,index,array) => value.bkName.includes(keyVal)||value.firstLetter.includes(keyVal)||value.bkCode.includes(keyVal)).map(item => {
          return {
            label: item.bkName+" - "+item.bkCode,
            value: item.bkCode
          }
        })
    })
  }else{
    getIndustryResearchReport('')
  }

}
function handleSearch(value) {
  getIndustryResearchReport(value)
}

const columns = computed(() => [
  {
    title: '行业',
    key: 'industryName',
    width: 120,
    render: (row) => h(NTag, { type: 'info', bordered: false }, { default: () => row.industryName })
  },
  {
    title: '标题',
    key: 'title',
    width: 300,
    ellipsis: { tooltip: true },
    render: (row) => h('a', { 
      style: 'cursor: pointer;',
      onClick: () => openWin(row.infoCode) 
    }, [
      h(NText, { type: 'success' }, { default: () => row.title })
    ])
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
    render: (row) => h(NEllipsis, { style: 'max-width: 120px' }, { default: () => row.researcher })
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
          onClick: () => getIndustryResearchReport('')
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
    <n-auto-complete  :options="options" placeholder="请输入行业名称关键词搜索"  clearable filterable  :on-select="handleSearch"   :on-update:value="EMDictCodeList" />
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