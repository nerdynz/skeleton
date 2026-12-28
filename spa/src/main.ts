import 'virtual:svg-icons-register'

import Satchel from '@nerdynz/satchel'
import * as Sentry from '@sentry/vue'
import { createApp } from 'vue'

import { client, TwirpError } from 'twirpscript'

import { createPinia } from 'pinia'

import App from './App.vue'
import router from './router'

import './assets/main.css'
import { redirectToLogin } from './access/access.store'

import 'floating-vue/dist/style.css'
import Buefy, { ConfigProgrammatic } from 'buefy'

const app = createApp(App)

// reports to Tindra, which takes the Sentry protocol. VITE_SENTRY_DSN is the project's DSN from Tindra
// (see pocketprotector's setup.md), set at build time; unset, nothing is sent
if (import.meta.env.VITE_SENTRY_DSN) {
  Sentry.init({
    app,
    dsn: import.meta.env.VITE_SENTRY_DSN,
    environment: import.meta.env.MODE,
  })
}

app.use(createPinia())
app.use(router)
app.use(Satchel, {
  twirpClient: client, // IMPORTANT
})

ConfigProgrammatic.setOptions({
  defaultSnackbarPosition: 'is-top',
  defaultIconPack: 'far',
  defaultIconComponent: 'Icon', // satchel's icon, registered globally by app.use(Satchel)
})
app.use(Buefy)

// requests ride on the session cookie, so an expired session is the only way to get here
client.on('error', (_context: unknown, err: TwirpError) => {
  if (err.code === 'unauthenticated') {
    redirectToLogin()
  }
})

// nothing renders until the first navigation is through, which waits on the session (see router.ts)
router.isReady().then(() => app.mount('#app'))
