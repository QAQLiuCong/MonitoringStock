import {defineConfig} from 'vite'
import vue from '@vitejs/plugin-vue'
import AutoImport from 'unplugin-auto-import/vite';
import Components from 'unplugin-vue-components/vite';
// 暂时注释掉 TDesignResolver，因为它可能导致了 CommonJS/ESM 兼容性问题
// import { TDesignResolver } from '@tdesign-vue-next/auto-import-resolver';

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [
      vue(),
      AutoImport({
          resolvers: [
              // TDesignResolver({ library: 'chat' })
          ],
      }),
      Components({
          resolvers: [
              // TDesignResolver({ library: 'chat' })
          ],
      }),
  ]
})
