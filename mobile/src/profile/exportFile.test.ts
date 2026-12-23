import { exportFileName, isPickerCancelled } from './exportFile'

describe('exportFileName', () => {
  it('names the file after the local date and time', () => {
    expect(exportFileName(new Date(2026, 11, 4, 9, 5))).toBe('sakuplan-ekspor-2026-12-04-0905.json')
  })
})

describe('isPickerCancelled', () => {
  it('recognizes the cancellation codes of both platforms', () => {
    expect(isPickerCancelled({ code: 'ERR_PICKER_CANCELLED' })).toBe(true)
    expect(isPickerCancelled({ code: 'ERR_FILE_PICKING_CANCELLED' })).toBe(true)
  })

  it('treats anything else as a real failure', () => {
    expect(isPickerCancelled({ code: 'ERR_UNABLE_TO_CREATE' })).toBe(false)
    expect(isPickerCancelled(new Error('boom'))).toBe(false)
    expect(isPickerCancelled(null)).toBe(false)
  })
})
