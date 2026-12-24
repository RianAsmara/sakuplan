import { noonUTC } from './date'
import { formatDateInput, parseDateInput } from './dateInput'

it('puts the slashes in while typing', () => {
  expect(formatDateInput('3')).toBe('3')
  expect(formatDateInput('3112')).toBe('31/12')
  expect(formatDateInput('31/12/20279')).toBe('31/12/2027')
})

it.each([
  ['31/12/2027', '2027-12-31'],
  ['29/02/2028', '2028-02-29'],
  ['29/02/2027', null],
  ['31/04/2027', null],
  ['10/13/2027', null],
  ['31/12/20', null],
  ['', null],
])('reads %s', (text, expected) => {
  expect(parseDateInput(text)).toBe(expected)
})

it('sends an instant that is the same date in Jakarta', () => {
  const day = new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Jakarta' })
  expect(day.format(new Date(noonUTC('2027-12-31')))).toBe('2027-12-31')
})
