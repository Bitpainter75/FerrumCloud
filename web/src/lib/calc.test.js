import { describe, it, expect } from 'vitest'
import { evaluate, tokenize, clean, formatNumber, inputNumber, loadHistory, pushHistory, saveHistory, historyKey } from './calc.js'

const v = (s) => evaluate(s).value
const e = (s) => evaluate(s).error

describe('calc evaluate', () => {
  it('does basic arithmetic with precedence', () => {
    expect(v('1+2*3')).toBe(7)
    expect(v('(1+2)*3')).toBe(9)
    expect(v('10-4-3')).toBe(3)
    expect(v('100/10/5')).toBe(2)
    expect(v('2*3+4*5')).toBe(26)
    expect(v('7/2')).toBe(3.5)
    expect(v(' 1 +  1 ')).toBe(2)
  })

  it('handles powers right-associative and above the sign', () => {
    expect(v('2^10')).toBe(1024)
    expect(v('2^3^2')).toBe(512)
    expect(v('-2^2')).toBe(-4)
    expect(v('(-2)^2')).toBe(4)
    expect(v('2^-1')).toBe(0.5)
    expect(v('4^0.5')).toBe(2)
    expect(v('3*2^2')).toBe(12)
  })

  it('handles signs', () => {
    expect(v('-5+3')).toBe(-2)
    expect(v('+5')).toBe(5)
    expect(v('3--2')).toBe(5)
    expect(v('3*-2')).toBe(-6)
    expect(v('-(2+3)')).toBe(-5)
    expect(v('--4')).toBe(4)
  })

  it('accepts decimal comma and point', () => {
    expect(v('1,5+1.5')).toBe(3)
    expect(v(',5*2')).toBe(1)
    expect(v('2.')).toBe(2)
    expect(v('1e3+1')).toBe(1001)
    expect(v('2,5E-1')).toBe(0.25)
    expect(e('1.000,5')).toBe('syntax')
    expect(e('1,2,3')).toBe('syntax')
    expect(e('.')).toBe('syntax')
  })

  it('treats percent like desk calculators', () => {
    expect(v('200+10%')).toBe(220)
    expect(v('200-10%')).toBe(180)
    expect(v('200*10%')).toBe(20)
    expect(v('200/10%')).toBe(2000)
    expect(v('50%')).toBe(0.5)
    expect(v('(200+10)%')).toBe(2.1)
    expect(v('100+50%+10%')).toBe(165)
    expect(v('200+10%*2')).toBeCloseTo(200.2)
    expect(v('-10%')).toBe(-0.1)
    expect(v('200+-10%')).toBe(180)
  })

  it('cleans floating point noise', () => {
    expect(v('0.1+0.2')).toBe(0.3)
    expect(v('0,1*3')).toBe(0.3)
    expect(v('1-0.9')).toBe(0.1)
    expect(v('1.1*1.1')).toBe(1.21)
    expect(Object.is(v('-0*5'), 0)).toBe(true)
    expect(clean(0.30000000000000004)).toBe(0.3)
  })

  it('reports errors instead of throwing', () => {
    expect(e('')).toBe('empty')
    expect(e('   ')).toBe('empty')
    expect(e('1/0')).toBe('divzero')
    expect(e('5/(2-2)')).toBe('divzero')
    expect(e('0^-1')).toBe('divzero')
    expect(e('(-8)^(1/3)')).toBe('invalid')
    expect(e('10^400')).toBe('overflow')
    expect(e('1+')).toBe('syntax')
    expect(e('*2')).toBe('syntax')
    expect(e('(1+2')).toBe('syntax')
    expect(e('1+2)')).toBe('syntax')
    expect(e('()')).toBe('syntax')
    expect(e('2 3')).toBe('syntax')
    expect(e('2(3)')).toBe('syntax')
    expect(e('abc')).toBe('syntax')
    expect(e('alert(1)')).toBe('syntax')
    expect(e('1;2')).toBe('syntax')
    expect(e('%')).toBe('syntax')
  })

  it('maps keypad symbols', () => {
    expect(v('6×7')).toBe(42)
    expect(v('8÷2')).toBe(4)
    expect(v('8−2')).toBe(6)
    expect(v('3·3')).toBe(9)
  })

  it('limits length and nesting', () => {
    expect(e('1+'.repeat(150) + '1')).toBe('syntax')
    expect(e('('.repeat(60) + '1' + ')'.repeat(60))).toBe('syntax')
    expect(v('('.repeat(20) + '1' + ')'.repeat(20))).toBe(1)
    expect(e('-'.repeat(100) + '1')).toBe('syntax')
  })

  it('tokenizes numbers and operators', () => {
    expect(tokenize('1,5 + 2')).toEqual([{ t: 'num', v: 1.5 }, { t: '+' }, { t: 'num', v: 2 }])
  })
})

describe('calc formatting', () => {
  it('formats per language', () => {
    expect(formatNumber(1234.5, 'de')).toBe('1.234,5')
    expect(formatNumber(1234.5, 'en')).toBe('1,234.5')
    expect(formatNumber(0.3, 'de')).toBe('0,3')
    expect(formatNumber(1e20, 'en')).toBe('1e+20')
    expect(formatNumber(1.5e20, 'de')).toBe('1,5e+20')
    expect(formatNumber(Infinity, 'en')).toBe('')
  })

  it('writes numbers the parser reads back', () => {
    expect(inputNumber(1234.5, 'de')).toBe('1234,5')
    expect(evaluate(inputNumber(1234.5, 'de')).value).toBe(1234.5)
    expect(evaluate(inputNumber(-0.25, 'en')).value).toBe(-0.25)
    expect(evaluate(inputNumber(1e21, 'de')).value).toBe(1e21)
  })
})

describe('calc history', () => {
  const store = () => {
    const m = new Map()
    return { getItem: (k) => (m.has(k) ? m.get(k) : null), setItem: (k, val) => m.set(k, String(val)) }
  }

  it('keeps the last ten, newest first, without direct duplicates', () => {
    let list = []
    for (let i = 0; i < 12; i++) list = pushHistory(list, `${i}+1`, i + 1)
    expect(list.length).toBe(10)
    expect(list[0]).toEqual({ expr: '11+1', value: 12 })
    list = pushHistory(list, '11+1', 12)
    expect(list.length).toBe(10)
    expect(list.filter((x) => x.expr === '11+1').length).toBe(1)
  })

  it('stores and loads, tolerating broken or missing storage', () => {
    const s = store()
    saveHistory([{ expr: '1+1', value: 2 }], s)
    expect(loadHistory(s)).toEqual([{ expr: '1+1', value: 2 }])
    s.setItem(historyKey, '{kaputt')
    expect(loadHistory(s)).toEqual([])
    s.setItem(historyKey, JSON.stringify([{ expr: 1 }, { expr: 'x', value: 'y' }, { expr: '2', value: 2 }]))
    expect(loadHistory(s)).toEqual([{ expr: '2', value: 2 }])
    const broken = { getItem: () => { throw new Error('denied') }, setItem: () => { throw new Error('denied') } }
    expect(loadHistory(broken)).toEqual([])
    expect(() => saveHistory([], broken)).not.toThrow()
    expect(loadHistory(null)).toEqual([])
  })
})
