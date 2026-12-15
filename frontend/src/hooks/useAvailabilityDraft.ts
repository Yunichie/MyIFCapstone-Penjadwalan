import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import type { BlokWaktu } from '@/api/types'
import { isApiError } from '@/api/errors'
import { blocksToSlots } from '@/lib/availability'

interface Options {
  saved: BlokWaktu[] | undefined
  save: (slots: Set<string>) => Promise<{ blok: BlokWaktu[] }>
  onSaved: (data: { blok: BlokWaktu[] }) => void
  savedMessage: string
  /** Called on 409 KETERSEDIAAN_DIPAKAI, e.g. to reload the schedules that use the hours. */
  onInUse: () => void
}

/** Unsaved grid edits, the save mutation, and its success / 409 KETERSEDIAAN_DIPAKAI state. */
export function useAvailabilityDraft({ saved, save, onSaved, savedMessage, onInUse }: Options) {
  const [draft, setDraft] = useState<Set<string> | null>(null)
  const [message, setMessage] = useState<string | null>(null)
  const [inUse, setInUse] = useState<string | null>(null)

  const mutation = useMutation({
    mutationFn: save,
    onSuccess: (data) => {
      onSaved(data)
      setDraft(null)
      setInUse(null)
      setMessage(savedMessage)
    },
    onError: (error) => {
      if (isApiError(error) && error.kode === 'KETERSEDIAAN_DIPAKAI') {
        setInUse(error.pesan)
        onInUse()
      }
    },
  })

  const selected = draft ?? (saved ? blocksToSlots(saved) : new Set<string>())

  const edit = (next: Set<string>) => {
    setDraft(next)
    setMessage(null)
    mutation.reset()
  }

  const toggle = (key: string) => {
    const next = new Set(selected)
    if (next.has(key)) next.delete(key)
    else next.add(key)
    edit(next)
  }

  /** Selects every key, or clears them all when they are already selected. */
  const toggleAll = (keys: string[]) => {
    const full = keys.every((key) => selected.has(key))
    const next = new Set(selected)
    for (const key of keys) {
      if (full) next.delete(key)
      else next.add(key)
    }
    edit(next)
  }

  const discard = () => {
    setDraft(null)
    setInUse(null)
    mutation.reset()
  }

  /** Clears the status messages, e.g. when switching to another defense type. */
  const resetStatus = () => {
    setMessage(null)
    setInUse(null)
    mutation.reset()
  }

  return {
    draft,
    selected,
    message,
    inUse,
    saving: mutation.isPending,
    /** A failed save other than KETERSEDIAAN_DIPAKAI. */
    saveError: mutation.isError && inUse === null ? mutation.error : null,
    submit: () => draft && mutation.mutate(draft),
    toggle,
    toggleAll,
    discard,
    resetStatus,
  }
}