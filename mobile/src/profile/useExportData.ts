import { useMutation } from '@tanstack/react-query'
import { Directory } from 'expo-file-system'
import { api } from '../api/client'
import { ApiError, statusFromError } from '../api/errors'
import type { components } from '../api/client'
import { exportFileName, isPickerCancelled } from './exportFile'

type Export = components['schemas']['Export']

/** The whole history in one answer takes longer than other requests. */
const EXPORT_TIMEOUT_MS = 120_000

async function pickFolder(): Promise<Directory | null> {
  try {
    return await Directory.pickDirectoryAsync()
  } catch (error) {
    if (isPickerCancelled(error)) return null
    throw error
  }
}

/**
 * Saves the export as a JSON file in a folder the user picks. The API returns
 * the whole export in the response, so nothing is emailed. The folder comes
 * first: cancelling the picker then fetches no financial data at all.
 *
 * Resolves to false when the user cancelled.
 */
export function useExportData() {
  return useMutation({
    mutationFn: async () => {
      const folder = await pickFolder()
      if (!folder) return false

      let data: Export
      try {
        const result = await api.post<Export>('/v1/exports', undefined, {
          timeout: EXPORT_TIMEOUT_MS,
        })
        data = result.data
      } catch (error) {
        throw new ApiError('failed_to_export_data', statusFromError(error))
      }

      const file = folder.createFile(exportFileName(new Date()), 'application/json')
      try {
        file.write(JSON.stringify(data, null, 2))
      } catch (error) {
        file.delete()
        throw error
      }
      return true
    },
  })
}
