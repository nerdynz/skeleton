import { SnackbarProgrammatic } from 'buefy'

// every message in the app goes through here so they all look the same:
// a snackbar across the top with an OK button to dismiss it
const snackbar = new SnackbarProgrammatic()

export function notifySuccess(message: string) {
  snackbar.open({ message, type: 'is-success', position: 'is-top', actionText: 'OK', pauseOnHover: true })
}

// errors stay up until OK is pressed, so they can't be missed
export function notifyError(message: string) {
  snackbar.open({ message, type: 'is-danger', position: 'is-top', actionText: 'OK', indefinite: true })
}

// twirp errors carry their text in msg rather than message
export function errorMessage(err: unknown): string {
  const e = err as { msg?: string; message?: string }
  return e?.msg ?? e?.message ?? String(err)
}
