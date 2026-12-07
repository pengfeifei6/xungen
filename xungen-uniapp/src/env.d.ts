/// <reference types="vite/client" />

declare module '*.vue' {
  import { DefineComponent } from 'vue'

  const component: DefineComponent<{}, {}, any>
  export default component
}

interface ImportMetaEnv {
  readonly VITE_APP_TITLE: string
  readonly VITE_APP_PORT: string
  readonly VITE_UNI_APPID: string
  readonly VITE_WX_APPID: string
  readonly VITE_SERVER_BASEURL: string
  readonly VITE_UPLOAD_BASEURL: string
  readonly VITE_DELETE_CONSOLE: string
  readonly VITE_SHOW_SOURCEMAP: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
