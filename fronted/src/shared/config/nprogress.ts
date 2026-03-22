import NProgress from 'nprogress'
import 'nprogress/nprogress.css'

NProgress.configure({
  easing: 'ease',
  minimum: 0.28,
  showSpinner: false,
  speed: 320,
  trickleSpeed: 180,
})

export default NProgress


