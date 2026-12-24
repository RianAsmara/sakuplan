import {
  promotedSuggestionCount,
  suggestionErrorMessage,
  suggestionKindLabel,
} from './suggestionDisplay'

describe('suggestionKindLabel', () => {
  it('uses the labels from the design', () => {
    expect(suggestionKindLabel('new')).toBe('Belum punya alokasi')
    expect(suggestionKindLabel('update')).toBe('Ubah alokasi')
  })
})

describe('promotedSuggestionCount', () => {
  it('promotes suggestions only with consent', () => {
    expect(promotedSuggestionCount(3, true)).toBe(3)
    expect(promotedSuggestionCount(3, false)).toBe(0)
  })

  it('is zero while either query is loading', () => {
    expect(promotedSuggestionCount(undefined, true)).toBe(0)
    expect(promotedSuggestionCount(3, undefined)).toBe(0)
  })
})

describe('suggestionErrorMessage', () => {
  it('names both conflict causes when applying', () => {
    expect(suggestionErrorMessage('apply', 409)).toContain('tidak lagi muat')
    expect(suggestionErrorMessage('dismiss', 409)).not.toContain('tidak lagi muat')
  })

  it('invites a retry only when one can help', () => {
    expect(suggestionErrorMessage('apply', 500)).toContain('Coba lagi')
    expect(suggestionErrorMessage('dismiss', 500)).toContain('Coba lagi')
    expect(suggestionErrorMessage('apply', 404)).not.toContain('Coba lagi')
  })
})
