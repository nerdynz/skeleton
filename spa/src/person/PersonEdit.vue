<template>
  <slideout
    :title="title"
    ref="popover"
    :actions="actions"
    @closed="$router.push({ name: 'PersonList' })"
  >
    <form v-if="record" @keyup.enter="save">
      <form-field class="mt-4" :validation="validation" @changed="validate" for="name" label="Name">
        <o-input label="Name" name="name" type="text" v-model="record.name" />
      </form-field>
      <form-field
        class="mt-4"
        :validation="validation"
        @changed="validate"
        for="username"
        label="Username"
      >
        <o-input name="Username" v-model="record.username"></o-input>
      </form-field>
      <form-field
        class="mt-4"
        :validation="validation"
        @changed="validate"
        for="email"
        label="Email"
      >
        <o-input name="Email" v-model="record.email"></o-input>
      </form-field>
      <form-field
        class="mt-4"
        :validation="validation"
        @changed="validate"
        for="phone"
        label="Phone"
      >
        <o-input label="Phone" name="phone" type="text" v-model="record.phone" />
      </form-field>
      <form-field class="mt-4" :validation="validation" @changed="validate" for="role" label="Role">
        <o-input label="Role" name="role" type="text" v-model="record.role" />
      </form-field>
      <form-field
        class="mt-4"
        :validation="validation"
        @changed="validate"
        for="initials"
        label="Initials"
      >
        <o-input label="Initials" name="initials" type="text" v-model="record.initials" />
      </form-field>
      <form-field
        class="mt-4"
        :validation="validation"
        @changed="validate"
        for="password"
        label="Password"
      >
        <o-input label="Password" name="password" type="text" v-model="record.password" />
      </form-field>
    </form>
    <LoadingRipple :on="['Loadpeople']" />
  </slideout>
</template>

<script lang="ts" setup>
import { type Person, LoadPerson, NewPerson, SavePerson, ValidatePerson } from './person.model'
import { type Validation, Slideout } from '@nerdynz/satchel'
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()

const isNew = $computed(() => {
  return !route.params?.ulid
})

const title = $computed(() => {
  return `${isNew ? 'Create' : 'Edit'} Person`
})

let validation: Validation = $ref({
  isValid: false,
})

const isValid = $computed(() => {
  return Object.keys(validation).length === 0
})

const popover = $ref<InstanceType<typeof Slideout>>()
let record: Person = $ref(await load())

async function load() {
  if (route.params?.ulid) {
    // EDIT
    return await LoadPerson({
      ulid: route.params?.ulid as string,
    })
  } else {
    return NewPerson()
  }
}

async function validate(fieldName = '') {
  validation = await ValidatePerson(record)
}

const actions = $computed(() => {
  return [
    {
      name: isNew ? 'Create' : 'Save',
      action: async () => {
        if (await save()) {
          popover!.close()
        }
      },
    },
    {
      name: 'Cancel',
      class: 'is-light',
      action: () => {
        popover!.close()
      },
    },
    {
      name: 'Delete',
      class: 'is-danger is-right',
      action: () => {
        // this.$personApi.delete(this.personUlid)
      },
    },
  ]
})

async function save(): Promise<boolean> {
  await validate()
  if (isValid) {
    record = await SavePerson(record!)
    router.replace({ name: 'PersonEdit', params: { ulid: record.personUlid } })
    return true
  }
  return false
}
</script>
