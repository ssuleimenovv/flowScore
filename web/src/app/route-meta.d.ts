import 'vue-router'
import type { TabId } from './layout/navigation'

// Typed route meta: the shell reads it to highlight the tab and pick the nav bar
declare module 'vue-router' {
  interface RouteMeta {
    tab?: TabId // which tab or section is active
    inner?: boolean // pushed screen: "Назад" and a title instead of the logo
    title?: string // a tab screen with its name in the phone's bar instead of the logo
    stubTitle?: string // temporary, for screens that are not built yet
    bare?: boolean // a screen of its own: no header, tab bar or credit (Вход)
    signedIn?: boolean // for the signed in only: a guest is sent to Вход
  }
}
