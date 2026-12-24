// The page's light source: a blurred image fixed behind the top of the page,
// which the glass header and tab bar pick up. A page sets it from its own
// content; leaving the page clears it unless the next page already set its own.
export const useAmbient = () => {
  const ambient = useState<string>('ambient', () => '')
  let mine = ''
  onBeforeUnmount(() => {
    if (ambient.value === mine) ambient.value = ''
  })
  return (url?: string | null) => {
    mine = url || ''
    ambient.value = mine
  }
}
