<template>
  <div style="padding: 20px;">
    <n-space vertical>
      <n-input-group>
        <n-input v-model:value="keyword" placeholder="输入关键词或股票代码" @keydown.enter="fetchComments" />
        <n-button type="primary" @click="fetchComments">
          查询
        </n-button>
      </n-input-group>

      <n-spin :show="loading">
        <n-data-table
          :columns="columns"
          :data="comments"
          :pagination="pagination"
          :bordered="false"
        />
      </n-spin>
    </n-space>
  </div>
</template>

<script setup>
import { h, ref, onMounted } from 'vue'
import { NSpace, NInputGroup, NInput, NButton, NDataTable, NSpin, NA } from 'naive-ui'
import { SearchStockComments, OpenURL } from '../../wailsjs/go/main/App'

const keyword = ref('')
const comments = ref([])
const loading = ref(false)

const pagination = ref({
  pageSize: 20
})

const columns = [
  {
    title: '股票名称',
    key: 'stockName',
    width: 120
  },
  {
    title: '标题',
    key: 'title',
    render(row) {
      return h(
        'a',
        {
          href: 'javascript:void(0)',
          onClick: () => {
             OpenURL(row.url)
          },
          style: 'text-decoration: none; color: #18a058; cursor: pointer;'
        },
        { default: () => row.title }
      )
    }
  },
  {
    title: '作者',
    key: 'author',
    width: 150
  },
  {
    title: '阅读/评论',
    key: 'readCount',
    width: 150,
    render(row) {
      return `${row.readCount} / ${row.commentCount}`
    }
  },
  {
    title: '发布时间',
    key: 'publishTime',
    width: 180
  },
  {
    title: '最后回复',
    key: 'lastTime',
    width: 180
  }
]

const fetchComments = async () => {
  if (!keyword.value) return
  loading.value = true
  try {
    const res = await SearchStockComments(keyword.value, 1)
    comments.value = res || []
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}
</script>
