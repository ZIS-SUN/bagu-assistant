/// <reference types="vite/client" />

declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<{}, {}, any>
  export default component
}

declare module 'howler' {
  export class Howl {
    constructor(options: {
      src: string[]
      volume?: number
      preload?: boolean
      [key: string]: any
    })
    play(): number
    stop(): this
    pause(): this
  }
}
