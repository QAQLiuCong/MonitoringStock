<script setup lang="ts">
import {h, computed} from 'vue'
import {onBeforeMount, onUnmounted, ref} from 'vue'
import {HotStock} from "../../wailsjs/go/main/App";
import KLineChart from "./KLineChart.vue";
import {ArrowBack, ArrowDown, ArrowUp} from "@vicons/ionicons5";
import {NText, NTag, NPopover, NIcon} from "naive-ui";

const {marketType}=defineProps(
    {
      marketType: {
        type: String,
        default: '10'
      }
    }
)
const task =ref()

const list  = ref([])

onBeforeMount(async () => {
  list.value = await HotStock(marketType)
  task.value = setInterval(async () => {
    list.value = await HotStock(marketType)
  }, 5000)
})
onUnmounted(()=>{
  clearInterval(task.value)
})

function getMarketCode(item) {
  if (item.exchange	 === 'SZ') {
    return item.code.toLowerCase()
  }
  if (item.exchange	 === 'SH') {
    return item.code.toLowerCase()
  }
  if (item.exchange	 === 'HK') {
    return (item.exchange + item.code).toLowerCase()
  }
  return ("gb_"+item.code).toLowerCase()
}

const columns = computed(() => [
  {
    title: '股票名称',
    key: 'name',
    width: 200,
    render: (row) => h(
      NPopover,
      { trigger: 'hover', placement: 'right' },
      {
        trigger: () => h(NTag, { type: 'info', bordered: false }, { default: () => row.name + ' ' + row.code }),
        default: () => h(KLineChart, {
          style: 'width: 800px',
          code: getMarketCode(row),
          chartHeight: 500,
          name: row.name,
          kDays: 20,
          darkTheme: true
        })
      }
    )
  },
  {
    title: '涨跌幅',
    key: 'percent',
    width: 100,
    render: (row) => h(NText, { type: row.percent > 0 ? 'error' : 'success' }, { default: () => row.percent + '%' })
  },
  {
    title: '当前价格',
    key: 'current',
    width: 100,
    render: (row) => h(NText, { type: 'info' }, { default: () => row.current })
  },
  {
    title: '热度',
    key: 'value',
    width: 100,
    render: (row) => h(NText, { type: 'info' }, { default: () => row.value })
  },
  {
    title: '热度变化',
    key: 'increment',
    width: 120,
    render: (row) => h('div', {}, [
      h(NText, { type: row.increment > 0 ? 'error' : 'success' }, { default: () => row.increment + ' ' }),
      h(NIcon, {}, { default: () => row.increment > 0 ? h(ArrowUp) : h(ArrowDown) })
    ])
  },
  {
    title: '排名变化',
    key: 'rank_change',
    width: 120,
    render: (row) => {
      if (row.rank_change === 0) {
        return h(NText, {}, { default: () => '' })
      }
      return h('div', {}, [
        h(NText, { type: row.rank_change > 0 ? 'error' : 'success' }, { default: () => row.rank_change + ' ' }),
        h(NIcon, {}, { default: () => row.rank_change > 0 ? h(ArrowUp) : h(ArrowDown) })
      ])
    }
  }
]);
</script>

<template>
  <n-data-table
    :columns="columns"
    :data="list"
    :max-height="'calc(100vh - 350px)'"
    :striped="true"
    :single-line="false"
    size="small"
    :row-key="(row) => row.code"
  />
</template>

<style scoped>

</style>