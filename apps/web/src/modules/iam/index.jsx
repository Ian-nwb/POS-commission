import { ShieldCheck, Users } from 'lucide-react'
import UsersPage from './pages/UsersPage'
import RolesPage from './pages/RolesPage'
import { PERM } from './perms'

export default {
  apiModule: 'iam',
  nav: [
    { group: 'Access', to: '/users', label: 'Users', icon: Users, perm: PERM.usersView },
    { group: 'Access', to: '/roles', label: 'Roles', icon: ShieldCheck, perm: PERM.usersView },
  ],
  routes: [
    { path: 'users', title: 'Users', perm: PERM.usersView, element: <UsersPage /> },
    { path: 'roles', title: 'Roles', perm: PERM.usersView, element: <RolesPage /> },
  ],
}
