// One toast for the whole app, drawn in app.vue. With an undo action it
// carries an Undo button and stays up a little longer.
interface Toast {
  id: number
  message: string
  undo: (() => Promise<void> | void) | null
}

export const useToast = () => {
  const toast = useState<Toast | null>('toast', () => null)

  const showToast = (message: string, undo: Toast['undo'] = null) => {
    const id = Date.now()
    toast.value = { id, message, undo }
    setTimeout(() => {
      if (toast.value?.id === id) toast.value = null
    }, undo ? 6000 : 3500)
  }

  const runUndo = async () => {
    const undo = toast.value?.undo
    toast.value = null
    await undo?.()
  }

  return { toast, showToast, runUndo }
}
