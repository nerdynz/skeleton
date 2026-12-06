import { ulid } from 'ulid'

import * as v from 'valibot'

import { useUserAccessStore } from '@/access/access.store'

import { Person } from '@/api/pb/person.pb'
import { validate, type Validation } from '@nerdynz/satchel'

export { Person, DeletePerson, LoadPerson, PagedPeople, SavePerson } from '@/api/pb/person.pb'

const PersonSchema = v.object({
  personUlid: v.pipe(v.string(), v.ulid()),
  siteUlid: v.pipe(v.string(), v.ulid()),
  dateCreated: v.pipe(v.string()),
  dateModified: v.pipe(v.string()),
  name: v.pipe(v.string()),
  username: v.pipe(v.string()),
  email: v.pipe(v.string(), v.minLength(5), v.email()),
  phone: v.pipe(v.string()),
  role: v.pipe(v.string()),
  initials: v.pipe(v.string()),
  password: v.pipe(v.string()),
})

export function NewPerson(): Person {
  return Person.initialize({
    siteUlid: useUserAccessStore().siteUlid,
    personUlid: ulid(),
  })
}

export function ValidatePerson(person: Person): Validation {
  return validate(person, PersonSchema)
}
