<template>
  <aside v-if="isShowingSidebar" class="main-navigation">
    <nav class="navbar">
      <NavStatic position="top" class="is-flex is-flex-direction-column is-align-items-center mb-3">
        <RouterLink to="/" class="nerdy-logo">
          <Icon icon="random-nerdy" />
        </RouterLink>
      </NavStatic>
      <NavLink
        :currentRoute="currentRoute"
        v-tooltip.right="route.meta.title"
        v-for="route in routes"
        :route="route"
        :key="route.path"
        :attr-sort-position="route.meta.sortPosition"
      />
      <NavLink
        :currentRoute="currentRoute"
        :route="{
          name: 'Toggle Color',
          meta: {
            title: 'Toggle Color',
            icon: 'fad-adjust',
            inSidebar: true,
            cssClass: 'is-bottom',
          },
        }"
        @click="toggleColorMode"
      />
      <NavLink
        :currentRoute="currentRoute"
        :route="{
          name: 'logout',
          path: '/logout',
          meta: { title: 'Logout', icon: 'free-logout', inSidebar: true, cssClass: 'is-bottom' },
        }"
      />
    </nav>
  </aside>
  <main
    :class="{
      'main-body': currentRoute.meta?.isBarebones !== true,
      'is-ready': true,
    }"
  >
    <RouterView />
  </main>
</template>

<script lang="ts" setup>
import { useRoute, useRouter, type RouteRecord } from 'vue-router'
import { NavLink } from '@nerdynz/satchel'
import { useUserAccessStore } from './access/access.store'
import { storeToRefs } from 'pinia'

import { useColorMode } from '@vueuse/core'

const mode = useColorMode({
  attribute: 'data-theme',
})

function toggleColorMode() {
  mode.value = mode.value === 'dark' ? 'light' : 'dark'
}

const currentRoute = useRoute()
const router = useRouter()

const { isLoggedIn } = storeToRefs(useUserAccessStore())

// hidden until the first navigation resolves (matched is empty on START_LOCATION)
const isShowingSidebar = $computed(() => {
  return isLoggedIn.value && currentRoute.matched.length > 0 && currentRoute.meta?.showSidebar !== false
})

const routes = $computed(() => {
  return router
    .getRoutes()
    .filter((route: RouteRecord) => route.meta.inSidebar)
    .sort((a, b) => ((a.meta.sortPosition as number) || 999) - ((b.meta.sortPosition as number) || 999))
})
</script>
<style lang="scss">
.main-navigation {
  .navbar {
    width: var(--satchel-sidebar-width, 5rem);
    position: fixed;
    height: 100vh;
    // box-shadow: 1px 0px 5px 0 rgba(0, 0, 0, 0.1);
    border-right: var(--sidebar-border-width, 1px) solid var(--sidebar-border-color, #444);
    display: flex;
    flex-direction: column;
  }
}

// bulma's modal card defaults to 2rem padding; this variable covers both the header and the footer.
// bulma declares it on .modal itself and main.css loads after this, hence the extra specificity
html .modal {
  --bulma-modal-card-head-padding: 1rem 1.25rem;
}

// violet edge + shadow on cards and boxes, matching the login page glow
html {
  --glow-card-edge: color-mix(in oklch, var(--bulma-primary) 10%, transparent);
  --glow-card-shadow: color-mix(in oklch, var(--bulma-primary) 18%, transparent);
  --glow-shadow: 0 0 0 1px var(--glow-card-edge), 0 12px 32px -8px var(--glow-card-shadow);
}

html[data-theme='dark'] {
  --glow-card-edge: color-mix(in oklch, var(--bulma-primary) 8%, transparent);
  --glow-card-shadow: color-mix(in oklch, var(--bulma-primary) 14%, transparent);
}

// bulma declares these on .card / .box themselves, hence the extra specificity
html .card {
  --bulma-card-shadow: var(--glow-shadow);
}
html .box {
  --bulma-box-shadow: var(--glow-shadow);
}

.main-navigation + section {
  margin-left: var(--satchel-sidebar-width, 5rem);
}

.loading-container {
  position: relative;
  min-height: 100vh;
}
</style>
