import { createApp } from 'vue'
import { createPinia } from 'pinia'
import 'element-plus/theme-chalk/dark/css-vars.css'
import {
  Odometer,
  Document,
  Reading,
  DocumentDelete,
  Collection,
  Share,
  ChatDotRound,
  DataAnalysis,
  Setting,
  Check,
  RefreshRight,
  TrendCharts,
  Plus,
  Upload,
  Delete,
  Connection,
  MagicStick,
  Folder,
  Download,
  ArrowLeft,
  ArrowUp,
  ArrowDown,
  Microphone,
  VideoPause,
  Loading,
  Fold,
  Expand,
  Timer,
  Search,
  VideoPlay,
} from '@element-plus/icons-vue'
import router from './router'
import App from './App.vue'
import './style.css'

const app = createApp(App)
const pinia = createPinia()

const usedIcons = {
  Odometer,
  Document,
  Reading,
  DocumentDelete,
  Collection,
  Share,
  ChatDotRound,
  DataAnalysis,
  Setting,
  Check,
  RefreshRight,
  TrendCharts,
  Plus,
  Upload,
  Delete,
  Connection,
  MagicStick,
  Folder,
  Download,
  ArrowLeft,
  ArrowUp,
  ArrowDown,
  Microphone,
  VideoPause,
  Loading,
  Fold,
  Expand,
  Timer,
  Search,
  VideoPlay,
}

for (const [key, component] of Object.entries(usedIcons)) app.component(key, component)

app.use(pinia)
app.use(router)
app.mount('#app')
