// v-lens: put it on a segmented control. It measures the child marked
// .active, .router-link-active or aria-selected="true" and hands its offset
// and width to the CSS lens (.lens-track::before in main.css).
const ACTIVE = '.active, .router-link-exact-active, [aria-selected="true"]'

type LensEl = HTMLElement & { _lens?: { place: () => void; stop: () => void } }

function attach(el: LensEl) {
  el.classList.add('lens-track')
  const place = () => {
    const item = el.querySelector<HTMLElement>(ACTIVE)
    if (!item || !item.offsetWidth) {
      el.style.setProperty('--lens-o', '0')
      return
    }
    el.style.setProperty('--lens-x', `${item.offsetLeft}px`)
    el.style.setProperty('--lens-w', `${item.offsetWidth}px`)
    el.style.setProperty('--lens-o', '1')
    // The first placement jumps; later ones slide.
    if (!el.classList.contains('lens-ready')) requestAnimationFrame(() => el.classList.add('lens-ready'))
  }
  const resize = new ResizeObserver(place)
  resize.observe(el)
  const mutate = new MutationObserver(place)
  mutate.observe(el, { subtree: true, attributes: true, attributeFilter: ['class', 'aria-selected'], childList: true })
  el._lens = { place, stop: () => { resize.disconnect(); mutate.disconnect() } }
  place()
}

export default defineNuxtPlugin((nuxtApp) => {
  nuxtApp.vueApp.directive('lens', {
    mounted: (el: LensEl) => attach(el),
    updated: (el: LensEl) => el._lens?.place(),
    unmounted: (el: LensEl) => el._lens?.stop(),
  })
})
