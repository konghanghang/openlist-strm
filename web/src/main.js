import { createApp } from 'vue'
// Element Plus 组件按需引入；基础变量需先于主题覆盖加载，消息类 API 由 JS 调用，样式需手动引入
import 'element-plus/theme-chalk/base.css'
import 'element-plus/es/components/message/style/css'
import 'element-plus/es/components/message-box/style/css'
import './styles/element-plus-theme.css'
import App from './App.vue'
import router from './router'

const app = createApp(App)
app.use(router)
app.mount('#app')
