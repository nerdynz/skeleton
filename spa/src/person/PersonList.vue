<template>
  <WithActions class="fh-card" headerClass="px-4 py-2 has-border-bottom" :actions="actions">
    <template #header>
      <TopNav title="People" :actions="actions">
        <template #right>
          <BInput
            v-model.trim="search"
            placeholder="Search..."
            @keyup.enter="loadData"
            @keyup.esc="clearSearch"
          />
        </template>
      </TopNav>
    </template>
    <DatatableAutoSizer @resize="loadWithRows" :count="records.length">
      <BTable
        datakey="personUlid"
        :data="records"
        paginated
        :per-page="limit"
        :backend-pagination="true"
        :backend-sorting="true"
        :total="total"
        :default-sort="['dateCreated', 'desc']"
        @sort="sort"
        @page-change="pageChange"
        :striped="true"
      >
        <BTableColumn v-slot="props">
          <RouterLink
            :to="{ name: 'PersonEdit', params: { ulid: props.row.personUlid } }"
            class="button is-small"
          >
            Edit
          </RouterLink>
        </BTableColumn>
        <BTableColumn v-slot="props" field="name" label="Name" sortable>
          {{ props.row.name }}
        </BTableColumn>
        <BTableColumn v-slot="props" field="username" label="Username" sortable>
          {{ props.row.username }}
        </BTableColumn>
        <BTableColumn v-slot="props" field="email" label="Email" sortable>
          {{ props.row.email }}
        </BTableColumn>
        <BTableColumn v-slot="props" field="phone" label="Phone" sortable>
          {{ props.row.phone }}
        </BTableColumn>
        <BTableColumn v-slot="props" field="role" label="Role" sortable>
          {{ props.row.role }}
        </BTableColumn>
        <BTableColumn v-slot="props" field="initials" label="Initials" sortable>
          {{ props.row.initials }}
        </BTableColumn>
        <BTableColumn v-slot="props" field="dateCreated" label="Date Created" sortable>
          {{ fmtDate(props.row.dateCreated) }}
        </BTableColumn>
        <BTableColumn v-slot="props" field="dateModified" label="Date Modified" sortable>
          {{ fmtDate(props.row.dateModified) }}
        </BTableColumn>
      </BTable>
    </DatatableAutoSizer>
    <LoadingRipple :on="['PagedPeople']" />
  </WithActions>
  <router-view />
</template>

<script lang="ts" setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useDatatable, fmtDate } from '@nerdynz/satchel'
import { PagedPeople, Person } from './person.model'

const router = useRouter()

const { records, total, limit, search, loadData, loadWithRows, sort, pageChange, clearSearch } =
  useDatatable<Person>(PagedPeople)

const actions = computed(() => [
  {
    name: 'Create Person',
    class: 'is-primary',
    action: () => router.push({ name: 'PersonCreate' }),
  },
])

loadData()
</script>
