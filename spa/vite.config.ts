import { fileURLToPath, URL } from 'node:url'
import path from 'path'

import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueJsx from '@vitejs/plugin-vue-jsx'
import vueDevTools from 'vite-plugin-vue-devtools'
import ReactivityTransform from '@vue-macros/reactivity-transform/vite'
import { createSvgIconsPlugin } from 'vite-plugin-svg-icons'

const iconPath = path.resolve(process.cwd(), 'src/assets/icons')

// where the spa is mounted: "/" for the whole site (the default, like cliq), or a prefix such as
// "/admin" set with APP_BASE.
const appBase = normaliseBase(process.env.APP_BASE ?? '/')

// the go server's own paths, which the dev server must proxy rather than serve. only needed when
// the spa owns "/": under a prefix, everything outside it is go's
const goPaths = ['/twirp/', '/logout', '/session', '/image', '/file', '/uploads/']

function normaliseBase(base: string) {
  const trimmed = base.trim().replace(/^\/+|\/+$/g, '')
  return trimmed ? `/${trimmed}/` : '/'
}

function escapeRegExp(s: string) {
  return s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

// https://vite.dev/config/
export default defineConfig({
  // the router picks this up via import.meta.env.BASE_URL
  base: appBase,
  build: {
    outDir: '../rpc/spa_dist',
    emptyOutDir: true,
    // kept out of the way of anything go serves at the root when the spa is mounted at "/"
    assetsDir: '_app',
  },
  plugins: [
    vue(),
    createSvgIconsPlugin({
      // Specify the icon folder to be cached
      iconDirs: [iconPath],
      // Specify symbolId format
      symbolId: 'icon-[dir]-[name]',
    }),
    vueJsx(),
    vueDevTools(),
    ReactivityTransform(),
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  clearScreen: false, // `task` runs go/fe/sass in one terminal — don't wipe the go logs

  server: {
    open: false,
    proxy:
      appBase === '/'
        ? { [`^(${goPaths.map(escapeRegExp).join('|')})`]: 'http://localhost:9095/' }
        : // everything outside the base goes to go (twirp, session, uploads...). vite's own dev
          // files all live under the base, so this can't swallow them
          { [`^/(?!${escapeRegExp(appBase.slice(1))})`]: 'http://localhost:9095/' },
  },
  css: {
    preprocessorOptions: {},
  },
})
