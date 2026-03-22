declare module 'nprogress' {
  interface NProgressOptions {
    easing?: string
    minimum?: number
    showSpinner?: boolean
    speed?: number
    trickleSpeed?: number
  }

  interface NProgressStatic {
    configure(options: NProgressOptions): void
    done(force?: boolean): void
    inc(amount?: number): void
    remove(): void
    set(progress: number): void
    start(): void
  }

  const NProgress: NProgressStatic
  export default NProgress
}


