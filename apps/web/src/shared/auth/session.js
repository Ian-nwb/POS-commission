import { create } from 'zustand'

const BRANCH_KEY = 'pos.branch'

// Access token lives in memory only; the refresh token is an httpOnly cookie.
export const useSession = create((set, get) => ({
  status: 'loading', // loading | authed | anon
  token: null,
  expiresAt: null,
  user: null,
  principal: null,
  branchId: localStorage.getItem(BRANCH_KEY),

  setSession: ({ access_token, expires_at, user, principal }) =>
    set({
      status: 'authed',
      token: access_token ?? get().token,
      expiresAt: expires_at ?? get().expiresAt,
      user,
      principal,
    }),
  clear: () => set({ status: 'anon', token: null, expiresAt: null, user: null, principal: null }),
  setBranch: (id) => {
    if (id) localStorage.setItem(BRANCH_KEY, id)
    else localStorage.removeItem(BRANCH_KEY)
    set({ branchId: id })
  },
}))

export function can(principal, perm) {
  if (!principal) return false
  return principal.permissions.includes('*') || principal.permissions.includes(perm)
}

export function useCan(perm) {
  return useSession((s) => can(s.principal, perm))
}
