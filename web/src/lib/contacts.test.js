import { describe, it, expect } from 'vitest'
import {
  formOf,
  fieldsOf,
  emptyFields,
  splitGroups,
  displayName,
  hasName,
  initials,
  letterOf,
  groupByLetter,
  sortContacts,
  splitBirthday,
  joinBirthday,
  addressLines,
  telHref,
  davUrls,
  uploadPhoto,
} from './contacts.js'

describe('contact form', () => {
  it('turns server fields into a form and back without empty entries', () => {
    const form = formOf({ given: ' Erika ', phones: [{ type: 'cell', value: '123' }], addresses: [{ city: 'Köln' }], groups: ['A'] })
    expect(form.addresses[0].type).toBe('home')
    expect(form.addresses[0].street).toBe('')
    form.phones.push({ type: 'work', value: '  ' })
    form.emails.push({ type: 'home', value: 'e@x.de ' })
    form.addresses.push({ type: 'work', street: '', city: '' })
    form.groups = 'A, b, a'
    const f = fieldsOf(form)
    expect(f.given).toBe('Erika')
    expect(f.phones).toEqual([{ type: 'cell', value: '123' }])
    expect(f.emails).toEqual([{ type: 'home', value: 'e@x.de' }])
    expect(f.addresses).toHaveLength(1)
    expect(f.groups).toEqual(['A', 'b'])
  })

  it('does not share lists with the server object', () => {
    const src = { phones: [{ type: 'cell', value: '1' }] }
    const form = formOf(src)
    form.phones[0].value = '2'
    expect(src.phones[0].value).toBe('1')
  })

  it('knows when a name is missing', () => {
    expect(hasName(emptyFields())).toBe(false)
    expect(hasName({ ...emptyFields(), org: 'ACME' })).toBe(true)
    expect(hasName({ ...emptyFields(), emails: [{ type: 'home', value: 'a@b.de' }] })).toBe(true)
  })

  it('builds the display name like the server', () => {
    expect(displayName({ formattedName: ' Dr. X ' })).toBe('Dr. X')
    expect(displayName({ prefix: 'Dr.', given: 'Erika', family: 'Muster' })).toBe('Dr. Erika Muster')
    expect(displayName({ org: 'ACME' })).toBe('ACME')
    expect(displayName({})).toBe('')
  })

  it('splits groups', () => {
    expect(splitGroups(' x, Y ,,y ')).toEqual(['x', 'Y'])
    expect(splitGroups(['a', 'A'])).toEqual(['a'])
  })
})

describe('names and sorting', () => {
  it('makes initials', () => {
    expect(initials('Erika Mustermann')).toBe('EM')
    expect(initials('anna')).toBe('A')
    expect(initials('')).toBe('?')
  })

  it('maps letters for the index bar', () => {
    expect(letterOf('Öztürk')).toBe('O')
    expect(letterOf('ärzte')).toBe('A')
    expect(letterOf('123')).toBe('#')
    expect(letterOf('')).toBe('#')
  })

  it('sorts with umlauts and groups by letter', () => {
    const list = sortContacts([{ sortKey: 'zander' }, { sortKey: 'öztürk' }, { sortKey: 'otto' }, { sortKey: 'ärger' }])
    expect(list.map((x) => x.sortKey)).toEqual(['ärger', 'otto', 'öztürk', 'zander'])
    expect(groupByLetter(list).map((g) => g.letter)).toEqual(['A', 'O', 'Z'])
  })
})

describe('dates and links', () => {
  it('splits and joins birthdays without year', () => {
    expect(splitBirthday('--05-01')).toEqual({ date: '2000-05-01', noYear: true })
    expect(splitBirthday('1980-05-01')).toEqual({ date: '1980-05-01', noYear: false })
    expect(joinBirthday('2000-05-01', true)).toBe('--05-01')
    expect(joinBirthday('1980-05-01', false)).toBe('1980-05-01')
    expect(joinBirthday('', true)).toBe('')
  })

  it('formats address lines and phone links', () => {
    expect(addressLines({ street: 'Hauptstr. 1', postalCode: '50667', city: 'Köln', country: 'DE' })).toEqual(['Hauptstr. 1', '50667 Köln', 'DE'])
    expect(telHref('+49 (170) 123-45')).toBe('tel:+4917012345')
  })

  it('builds the dav addresses', () => {
    const u = davUrls('https://nas.example.org/', 'anna')
    expect(u.principal).toBe('https://nas.example.org/dav/principals/anna/')
    expect(u.carddav).toBe('https://nas.example.org/dav/addressbooks/anna/')
    expect(u.secure).toBe(true)
    expect(davUrls('http://192.168.1.2:8080', 'a').secure).toBe(false)
  })
})

describe('raw uploads', () => {
  it('sends the photo with the csrf header', async () => {
    let seen
    const fetchImpl = async (url, init) => {
      seen = { url, init }
      return { ok: true, json: async () => ({ id: 1 }) }
    }
    await uploadPhoto(7, { type: 'image/png' }, fetchImpl)
    expect(seen.url).toBe('/api/m/contacts/contacts/7/photo')
    expect(seen.init.method).toBe('PUT')
    expect(seen.init.headers['X-FerrumNix']).toBe('1')
  })
})
