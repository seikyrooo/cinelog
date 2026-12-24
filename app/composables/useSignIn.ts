// Sends a guest to sign in; the sign-in page brings them back to this page.
export const useSignIn = () => {
  const route = useRoute()
  return () => navigateTo({ path: '/login', query: { redirect: route.fullPath } })
}
