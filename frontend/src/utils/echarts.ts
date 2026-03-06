import { use, init, getInstanceByDom, type EChartsType } from 'echarts/core'
import { LineChart, RadarChart, HeatmapChart, GraphChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  GridComponent,
  VisualMapComponent,
  CalendarComponent,
  GraphicComponent,
} from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'

use([
  LineChart,
  RadarChart,
  HeatmapChart,
  GraphChart,
  TitleComponent,
  TooltipComponent,
  GridComponent,
  VisualMapComponent,
  CalendarComponent,
  GraphicComponent,
  CanvasRenderer,
])

const echarts = {
  init,
  getInstanceByDom,
}

export type { EChartsType }
export default echarts
