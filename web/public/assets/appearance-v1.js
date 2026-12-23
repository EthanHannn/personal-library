// 在正文绘制前恢复门户配色，跨站偏好优先。
(() => {
  const valid = new Set(['mulberry', 'graphite', 'pine', 'cobalt', 'editorial-ink', 'nordic-slate', 'terracotta', 'iris'])
  let theme = 'mulberry'
  try {
    const stored = localStorage.getItem('suite_theme')
    if (valid.has(stored)) theme = stored
  } catch {}
  try {
    const shared = document.cookie.split(/; */).find(item => item.startsWith('suite_theme='))?.slice(12)
    if (valid.has(shared)) theme = shared
  } catch {}
  document.documentElement.dataset.theme = theme
})()
