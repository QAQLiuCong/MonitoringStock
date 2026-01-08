<script setup>

import {h, computed} from "vue";
import {NText, NTag, NButton, NPopover, useMessage} from "naive-ui";
import {onBeforeUnmount, onMounted, ref} from "vue";
import {GetMoneyRankSina} from "../../wailsjs/go/main/App";
import KLineChart from "./KLineChart.vue";

const props = defineProps({
  headerTitle: {
    type: String,
    default: '净流入额排名'
  },
  sort: {
    type: String,
    default: 'netamount'
  },
})
const message = useMessage()
const dataList= ref([])
const sort = ref(props.sort)
const interval = ref(null)

onMounted(()=>{
  sort.value=props.sort
  GetMoneyRankSinaData()
  interval.value=setInterval(()=>{
    GetMoneyRankSinaData()
  },1000*60)
})

onBeforeUnmount(()=>{
  clearInterval(interval.value)
})

function GetMoneyRankSinaData(){
  message.loading("正在刷新数据...")
  GetMoneyRankSina(sort.value).then(result => {
    if(result.length>0){
      dataList.value = result
    }
  })
}

const columns = computed(() => {
  const baseColumns = [
    {
      title: '代码',
      key: 'symbol',
      width: 100,
      render: (row) => h(NTag, { bordered: false, type: 'info' }, { default: () => row.symbol })
    },
    {
      title: '名称',
      key: 'name',
      width: 120,
      render: (row) => h(
        NPopover,
        { trigger: 'hover', placement: 'right' },
        {
          trigger: () => h(
            NButton,
            { 
              tag: 'a', 
              text: true, 
              type: row.changeratio > 0 ? 'error' : 'success', 
              bordered: false 
            },
            { default: () => row.name }
          ),
          default: () => h(KLineChart, {
            style: 'width: 800px',
            code: row.symbol,
            chartHeight: 500,
            name: row.name,
            kDays: 20,
            darkTheme: true
          })
        }
      )
    },
    {
      title: '最新价',
      key: 'trade',
      width: 100,
      render: (row) => h(NText, { type: row.changeratio > 0 ? 'error' : 'success' }, { default: () => row.trade })
    },
    {
      title: '涨跌幅',
      key: 'changeratio',
      width: 100,
      render: (row) => h(NText, { type: row.changeratio > 0 ? 'error' : 'success' }, { default: () => (row.changeratio * 100).toFixed(2) + '%' })
    },
    {
      title: '换手率',
      key: 'turnover',
      width: 100,
      render: (row) => h(NText, { type: row.turnover > 500 ? 'error' : 'info' }, { default: () => (row.turnover / 100).toFixed(2) + '%' })
    },
    {
      title: '成交额/万',
      key: 'amount',
      width: 120,
      render: (row) => h(NText, { type: 'info' }, { default: () => (row.amount / 10000).toFixed(2) })
    },
    {
      title: '流出资金/万',
      key: 'outamount',
      width: 130,
      render: (row) => h(NText, { type: 'info' }, { default: () => (row.outamount / 10000).toFixed(2) })
    },
    {
      title: '流入资金/万',
      key: 'inamount',
      width: 130,
      render: (row) => h(NText, { type: 'info' }, { default: () => (row.inamount / 10000).toFixed(2) })
    },
    {
      title: '净流入/万',
      key: 'netamount',
      width: 120,
      render: (row) => h(NText, { type: 'info' }, { default: () => (row.netamount / 10000).toFixed(2) })
    },
    {
      title: '净流入率',
      key: 'ratioamount',
      width: 100,
      render: (row) => h(NText, { type: row.ratioamount > 0 ? 'error' : 'success' }, { default: () => (row.ratioamount * 100).toFixed(2) + '%' })
    }
  ];

  // 根据 sort 值动态添加列
  if (sort.value === 'r0_net' || sort.value === 'r0_out') {
    baseColumns.push({
      title: '主力流出/万',
      key: 'r0_out',
      width: 130,
      render: (row) => h(NText, { type: 'success' }, { default: () => (row.r0_out / 10000).toFixed(2) })
    });
  }

  if (sort.value === 'r0_net') {
    baseColumns.push({
      title: '主力流入/万',
      key: 'r0_in',
      width: 130,
      render: (row) => h(NText, { type: 'error' }, { default: () => (row.r0_in / 10000).toFixed(2) })
    });
    baseColumns.push({
      title: '主力净流入/万',
      key: 'r0_net',
      width: 140,
      render: (row) => h(NText, { type: row.r0_net > 0 ? 'error' : 'success' }, { default: () => (row.r0_net / 10000).toFixed(2) })
    });
  }

  baseColumns.push({
    title: '主力净流入率',
    key: 'r0_ratio',
    width: 130,
    render: (row) => h(NText, { type: row.r0_ratio > 0 ? 'error' : 'success' }, { default: () => (row.r0_ratio * 100).toFixed(2) + '%' })
  });

  if (sort.value === 'r3_net' || sort.value === 'r3_out') {
    baseColumns.push({
      title: '散户流出/万',
      key: 'r3_out',
      width: 130,
      render: (row) => h(NText, { type: 'success' }, { default: () => (row.r3_out / 10000).toFixed(2) })
    });
  }

  if (sort.value === 'r3_net') {
    baseColumns.push({
      title: '散户流入/万',
      key: 'r3_in',
      width: 130,
      render: (row) => h(NText, { type: 'error' }, { default: () => (row.r3_in / 10000).toFixed(2) })
    });
    baseColumns.push({
      title: '散户净流入/万',
      key: 'r3_net',
      width: 140,
      render: (row) => h(NText, { type: row.r3_net > 0 ? 'error' : 'success' }, { default: () => (row.r3_net / 10000).toFixed(2) })
    });
  }

  baseColumns.push({
    title: '散户净流入率',
    key: 'r3_ratio',
    width: 130,
    render: (row) => h(NText, { type: row.r3_ratio > 0 ? 'error' : 'success' }, { default: () => (row.r3_ratio * 100).toFixed(2) + '%' })
  });

  return baseColumns;
});
</script>

<template>
  <n-data-table
    :columns="columns"
    :data="dataList"
    :max-height="'calc(100vh - 250px)'"
    :striped="true"
    :single-line="false"
    size="small"
    :row-key="(row) => row.symbol"
  />
</template>

<style scoped>

</style>