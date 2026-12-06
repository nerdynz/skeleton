<template>
  <section class="section">
    <h1 class="title">Hello {{ user.name || user.email }}</h1>
    <p class="subtitle">This is skeleton's admin. Start here, or delete this page.</p>
    <div class="content">
      <ul>
        <li><RouterLink to="/uploads">Uploads</RouterLink> shows the shared image and file upload components.</li>
        <li><RouterLink to="/people">People</RouterLink> is a generated list and edit screen (Twirp).</li>
      </ul>
    </div>
  </section>
</template>

<script lang="ts" setup>
import { storeToRefs } from 'pinia'
import { useUserAccessStore } from './access/access.store'

const { user } = storeToRefs(useUserAccessStore())
</script>
