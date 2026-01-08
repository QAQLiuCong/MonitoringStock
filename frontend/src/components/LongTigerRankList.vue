<script setup lang="ts">
import {h, computed} from 'vue'
import {onBeforeMount, ref} from 'vue'
import {LongTigerRank} from "../../wailsjs/go/main/App";
import {ArrowDownOutline} from "@vicons/ionicons5";
import _ from "lodash";
import KLineChart from "./KLineChart.vue";
import MoneyTrend from "./moneyTrend.vue";
import {NButton, NText, NTag, NPopover, NIcon, useMessage} from "naive-ui";
const message = useMessage()

const lhbList=  ref([])
const EXPLANATIONs = ref([])

const today = new Date();
const year = today.getFullYear();
const month = String(today.getMonth() + 1).padStart(2, '0'); // 月份从0开始，需要+1
const day = String(today.getDate()).padStart(2, '0');

// 常见格式：YYYY-MM-DD
const formattedDate = `${year}-${month}-${day}`;

const SearchForm=  ref({
  dateValue:  formattedDate,
  EXPLANATION:null,
})

onBeforeMount(() => {
  longTiger(formattedDate);
})
function longTiger_old(date) {
  if(date) {
    SearchForm.value.dateValue = date
  }
  let loading1=message.loading("正在获取龙虎榜数据...",{
    duration: 0,
  })
  LongTigerRank(date).then(res => {
    lhbList.value = res
    loading1.destroy()
    if (res.length === 0) {
      message.info("暂无数据,请切换日期")
    }
    EXPLANATIONs.value=_.uniqBy(_.map(lhbList.value,function (item){
      return {
        label: item['EXPLANATION'],
        value: item['EXPLANATION'],
      }
    }),'label');
  })
}

function longTiger(date) {
  if (date) {
    SearchForm.value.dateValue = date;
  }

  let loading1 = message.loading("正在获取龙虎榜数据...", {
    duration: 0,
  });

  const fetchDate = (currentDate, retryCount = 0) => {
    if (retryCount > 7) { // 防止无限循环，最多尝试7次
      lhbList.value = [];
      EXPLANATIONs.value = [];
      loading1.destroy();
      message.info("暂无历史数据");
      return;
    }

    LongTigerRank(currentDate).then(res => {
      if (res.length === 0) {
        const previousDate = new Date(currentDate);
        previousDate.setDate(previousDate.getDate() - 1);

        const year = previousDate.getFullYear();
        const month = String(previousDate.getMonth() + 1).padStart(2, '0');
        const day = String(previousDate.getDate()).padStart(2, '0');
        const prevFormattedDate = `${year}-${month}-${day}`;

        message.info(`当前日期 ${currentDate} 暂无数据，尝试查询前一日：${prevFormattedDate}`);

        SearchForm.value.dateValue = prevFormattedDate;
        fetchDate(prevFormattedDate, retryCount + 1); // 递归调用
      } else {
        lhbList.value = res;
        loading1.destroy();
        EXPLANATIONs.value = _.uniqBy(_.map(lhbList.value, function (item) {
          return {
            label: item['EXPLANATION'],
            value: item['EXPLANATION'],
          };
        }), 'label');
      }
    }).catch(err => {
      loading1.destroy();
      message.error("获取数据失败，请重试");
      console.error(err);
    });
  };

  fetchDate(date || formattedDate);
}

function handleEXPLANATION(value, option){
  SearchForm.value.EXPLANATION = value
  if(value){
    LongTigerRank(SearchForm.value.dateValue).then(res => {
      lhbList.value=_.filter(res, function(o) { return o['EXPLANATION']===value; });
      if (res.length === 0) {
        message.info("暂无数据,请切换日期")
      }
    })
  }else{
    longTiger(SearchForm.value.dateValue)
  }
}

const columns = computed(() => [
  {
    title: '代码',
    key: 'SECUCODE',
    width: 100,
    render: (row) => h(NTag, { bordered: false, type: 'info' }, { 
      default: () => row.SECUCODE.split('.')[1].toLowerCase() + row.SECUCODE.split('.')[0] 
    })
  },
  {
    title: '名称',
    key: 'SECURITY_NAME_ABBR',
    width: 100,
    render: (row) => h(
      NPopover,
      { trigger: 'hover', placement: 'right' },
      {
        trigger: () => h(
          NButton,
          { 
            tag: 'a', 
            text: true, 
            type: row.CHANGE_RATE > 0 ? 'error' : 'success', 
            bordered: false 
          },
          { default: () => row.SECURITY_NAME_ABBR }
        ),
        default: () => h(KLineChart, {
          style: 'width: 800px',
          code: row.SECUCODE.split('.')[1].toLowerCase() + row.SECUCODE.split('.')[0],
          chartHeight: 500,
          name: row.SECURITY_NAME_ABBR,
          kDays: 20,
          darkTheme: true
        })
      }
    )
  },
  {
    title: '收盘价',
    key: 'CLOSE_PRICE',
    width: 100,
    render: (row) => h(NText, { type: row.CHANGE_RATE > 0 ? 'error' : 'success' }, { default: () => row.CLOSE_PRICE })
  },
  {
    title: '涨跌幅',
    key: 'CHANGE_RATE',
    width: 100,
    render: (row) => h(NText, { type: row.CHANGE_RATE > 0 ? 'error' : 'success' }, { default: () => row.CHANGE_RATE.toFixed(2) + '%' })
  },
  {
    title: '龙虎榜净买额(万)',
    key: 'BILLBOARD_NET_AMT',
    width: 150,
    render: (row) => h(
      NPopover,
      { trigger: 'hover', placement: 'right' },
      {
        trigger: () => h(
          NButton,
          { 
            tag: 'a', 
            text: true, 
            type: row.BILLBOARD_NET_AMT > 0 ? 'error' : 'success', 
            bordered: false 
          },
          { default: () => (row.BILLBOARD_NET_AMT / 10000).toFixed(2) }
        ),
        default: () => h(MoneyTrend, {
          code: row.SECUCODE.split('.')[1].toLowerCase() + row.SECUCODE.split('.')[0],
          name: row.SECURITY_NAME_ABBR,
          days: 360,
          darkTheme: true,
          chartHeight: 500,
          style: 'width: 800px'
        })
      }
    )
  },
  {
    title: '龙虎榜买入额(万)',
    key: 'BILLBOARD_BUY_AMT',
    width: 150,
    render: (row) => h(NText, { type: 'error' }, { default: () => (row.BILLBOARD_BUY_AMT / 10000).toFixed(2) })
  },
  {
    title: '龙虎榜卖出额(万)',
    key: 'BILLBOARD_SELL_AMT',
    width: 150,
    render: (row) => h(NText, { type: 'success' }, { default: () => (row.BILLBOARD_SELL_AMT / 10000).toFixed(2) })
  },
  {
    title: '龙虎榜成交额(万)',
    key: 'BILLBOARD_DEAL_AMT',
    width: 150,
    render: (row) => h(NText, { type: 'info' }, { default: () => (row.BILLBOARD_DEAL_AMT / 10000).toFixed(2) })
  },
  {
    title: () => h('div', {}, ['换手率 ', h(NIcon, {}, { default: () => h(ArrowDownOutline) })]),
    key: 'TURNOVERRATE',
    width: 120,
    render: (row) => h(NText, { type: 'info' }, { default: () => row.TURNOVERRATE.toFixed(2) + '%' })
  },
  {
    title: '流通市值(亿)',
    key: 'FREE_MARKET_CAP',
    width: 130,
    render: (row) => h(NText, { type: 'info' }, { default: () => (row.FREE_MARKET_CAP / 100000000).toFixed(2) })
  },
  {
    title: '上榜原因',
    key: 'EXPLANATION',
    width: 200,
    render: (row) => h(NText, { type: 'info' }, { default: () => row.EXPLANATION })
  }
]);
</script>

<template>
<div style="height:100%">
    <n-form :model="SearchForm" >
    <n-grid :cols="24" :x-gap="24">
      <n-form-item-gi  :span="4" label="日期" path="dateValue" label-placement="left">
        <n-date-picker   v-model:formatted-value="SearchForm.dateValue"
                         value-format="yyyy-MM-dd"  type="date"  :on-update:value="(v,v2)=>longTiger(v2)"/>

      </n-form-item-gi>
      <n-form-item-gi :span="8" label="上榜原因" path="EXPLANATION" label-placement="left">
        <n-select  clearable placeholder="上榜原因过滤" v-model:value="SearchForm.EXPLANATION" :options="EXPLANATIONs" :on-update:value="handleEXPLANATION"/>
      </n-form-item-gi>
      <n-form-item-gi :span="10" label=""  label-placement="left">
        <n-text type="error">*当天的龙虎榜数据通常在收盘结束后一小时左右更新</n-text>
      </n-form-item-gi>
    </n-grid>
  </n-form>
  <n-data-table
    :columns="columns"
    :data="lhbList"
    :max-height="'calc(100vh - 240px)'"
    :striped="true"
    :single-line="false"
    :row-key="(row, index) => index"
  />
</div>
</template>

<style scoped>

</style>