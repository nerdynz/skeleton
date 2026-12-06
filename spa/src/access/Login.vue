<template>
  <div class="login-page">
    <div class="login py-5 px-5 card">
      <h3 class="title is-3">Login</h3>
      <form v-if="usePassword" @submit.prevent="loginWithPassword">
        <FormField for="email" label="Email">
          <input
            class="input"
            v-model="email"
            name="email"
            type="email"
            autocomplete="username"
            autofocus
            required
          />
        </FormField>
        <FormField for="password" label="Password" class="mt-4">
          <input
            class="input"
            v-model="password"
            name="password"
            type="password"
            autocomplete="current-password"
            required
          />
        </FormField>
        <FormField v-if="sites.length > 1" for="siteUlid" label="Site" class="mt-4">
          <BSelect v-model="siteUlid" name="siteUlid" placeholder="Pick a site" expanded>
            <option v-for="site in sites" :key="site.siteUlid" :value="site.siteUlid">{{ site.name }}</option>
          </BSelect>
        </FormField>
        <BButton native-type="submit" class="mt-4 is-primary is-fullwidth" :loading="isBusy">Login</BButton>
        <div class="mt-4">
          <a @click="switchTo(false)">Email me a code instead</a>
        </div>
      </form>
      <form v-else-if="!codeSent" @submit.prevent="sendCode()">
        <FormField for="email" label="Email">
          <input
            class="input"
            v-model="email"
            name="email"
            type="email"
            autocomplete="email"
            autofocus
            required
          />
        </FormField>
        <FormField v-if="sites.length > 1" for="siteUlid" label="Site" class="mt-4">
          <BSelect v-model="siteUlid" name="siteUlid" placeholder="Pick a site" expanded>
            <option v-for="site in sites" :key="site.siteUlid" :value="site.siteUlid">{{ site.name }}</option>
          </BSelect>
        </FormField>
        <BButton native-type="submit" class="mt-4 is-primary is-fullwidth" :loading="isBusy">
          Email me a code
        </BButton>
        <div class="mt-4">
          <a @click="switchTo(true)">Use a password instead</a>
        </div>
      </form>
      <form v-else @submit.prevent="login">
        <p class="mb-4">We've emailed a 6 digit code to {{ email }}. It's valid for 10 minutes.</p>
        <FormField for="code" label="Code">
          <input
            class="input"
            v-model="code"
            name="code"
            inputmode="numeric"
            autocomplete="one-time-code"
            maxlength="6"
            autofocus
            required
          />
        </FormField>
        <BButton native-type="submit" class="mt-4 is-primary is-fullwidth" :loading="isBusy">Login</BButton>
        <div class="is-flex is-justify-content-space-between mt-4">
          <a @click="startOver">Use a different email</a>
          <a @click="sendCode(true)">Send a new code</a>
        </div>
      </form>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { useRoute, useRouter } from 'vue-router'
import { errorMessage, notifyError, notifySuccess } from '@/utils/notify'
import { type Site, useUserAccessStore } from './access.store'

const userAccess = useUserAccessStore()
const route = useRoute()
const router = useRouter()

let email = $ref('')
let siteUlid = $ref('')
let code = $ref('')
let password = $ref('')
let usePassword = $ref(true)
let sites: Site[] = $ref([])
let codeSent = $ref(false)
let isBusy = $ref(false)

// only paths inside the spa, so ?next= can't bounce a fresh login off somewhere else
function safeNext() {
  const next = route.query.next
  if (typeof next !== 'string' || !next.startsWith('/') || next.startsWith('//') || next.startsWith('/login')) {
    return '/'
  }
  return next
}

async function loginWithPassword() {
  if (isBusy) return
  isBusy = true
  try {
    const refused = await userAccess.loginWithPassword(email, password, siteUlid)
    if (!refused) {
      router.replace(safeNext())
      return
    }
    sites = refused.sites
    siteUlid = refused.siteUlid
    if (refused.error) {
      password = ''
    }
    notifyError(refused.error || refused.siteError || 'Login failed')
  } catch (err) {
    notifyError(errorMessage(err))
  } finally {
    isBusy = false
  }
}

// swaps between the password and the emailed code, keeping the email. the sites belong to
// whichever way found them, so they're asked for again
function switchTo(withPassword: boolean) {
  usePassword = withPassword
  sites = []
  siteUlid = ''
  startOver()
}

async function sendCode(resend = false) {
  if (isBusy) return
  isBusy = true
  try {
    const step = await userAccess.sendCode(email, siteUlid, resend)
    sites = step.sites
    siteUlid = step.siteUlid
    if (step.error || step.siteError) {
      notifyError(step.error || step.siteError!)
      return
    }
    codeSent = step.codeSent
    if (step.notice) {
      notifySuccess(step.notice)
    }
  } catch (err) {
    notifyError(errorMessage(err))
  } finally {
    isBusy = false
  }
}

async function login() {
  if (isBusy) return
  isBusy = true
  try {
    await userAccess.login(email, siteUlid, code)
    router.replace(safeNext())
  } catch (err) {
    code = ''
    notifyError(errorMessage(err))
  } finally {
    isBusy = false
  }
}

function startOver() {
  codeSent = false
  code = ''
}
</script>
<style lang="scss">
// soft violet glow: an accent glow up top behind the card
// and a faint cool wash rising from the bottom edge, over the plain scheme background
.login-page {
  --glow-accent: color-mix(in oklch, var(--bulma-primary) 10%, transparent);
  --glow-wash: color-mix(in oklch, var(--bulma-info) 6%, transparent);

  // <main> is a shrink-to-fit flex item on barebones routes, so size against the viewport
  width: 100vw;
  min-height: 100dvh;
  display: grid;
  place-items: center;
  background:
    radial-gradient(ellipse 60% 50% at 50% 28%, var(--glow-accent), transparent 70%),
    radial-gradient(ellipse 90% 50% at 50% 110%, var(--glow-wash), transparent 70%), var(--bulma-scheme-main);
}

html[data-theme='dark'] .login-page {
  --glow-accent: color-mix(in oklch, var(--bulma-primary) 18%, transparent);
}

.login {
  width: 30vw;
  min-width: min(400px, 92vw);
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  justify-content: center;
}
</style>
