import type { RouterScrollBehavior } from 'vue-router'

let waiting: AbortController | undefined

export function cancelRestore() {
  waiting?.abort()
}

// 路由已切换时列表可能还在取数。等到页面容得下原坐标，用户先操作则让出控制权。
export const scrollBehavior: RouterScrollBehavior = (to, from, saved) => {
  cancelRestore()
  const main = document.getElementById('main')
  if (!main || to.path.startsWith('/read/')) return { top: 0 }
  if (from.matched.length && from.path !== to.path && !document.querySelector('dialog[open]')) {
    main.focus({ preventScroll: true })
  }
  if (!saved?.top || document.documentElement.scrollHeight >= saved.top + innerHeight) {
    return saved ?? { top: 0 }
  }
  const position = saved
  const controller = new AbortController()
  waiting = controller
  return new Promise(resolve => {
    const observer = new ResizeObserver(() => {
      if (document.documentElement.scrollHeight >= saved.top + innerHeight - 1) finish(true)
    })
    const timeout = window.setTimeout(() => finish(true), 12000)
    function finish(restore: boolean) {
      if (waiting !== controller) return
      observer.disconnect()
      clearTimeout(timeout)
      waiting = undefined
      resolve(restore ? position : false)
      controller.abort()
    }
    controller.signal.addEventListener('abort', () => finish(false), { once: true })
    for (const event of ['pointerdown', 'touchstart', 'wheel', 'keydown']) {
      window.addEventListener(event, cancelRestore, { capture: true, passive: true, signal: controller.signal })
    }
    observer.observe(main)
  })
}
