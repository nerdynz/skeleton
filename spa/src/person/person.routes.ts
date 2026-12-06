const personRoutes = [
  {
    name: 'PersonList',
    path: '/people',
    meta: {
      title: 'People',
      icon: 'fad-user',
      inSidebar: true,
      sortPosition: 3,
    },
    component: () => import('./PersonList.vue'),
    children: [
      {
        name: 'PersonCreate',
        path: '/people/create',
        meta: {
          title: 'Person Create',
        },
        component: () => import('./PersonEdit.vue'),
      },
      {
        name: 'PersonEdit',
        path: '/people/edit/:ulid',
        meta: {
          title: 'Person Edit',
        },
        component: () => import('./PersonEdit.vue'),
      },
    ],
  },
]

export default personRoutes
