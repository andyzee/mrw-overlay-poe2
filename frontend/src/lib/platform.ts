import { System } from '@wailsio/runtime'

// WKWebView can mount the Svelte UI before Wails publishes its environment.
export const isMac = System.IsMac() || navigator.platform.startsWith('Mac')
