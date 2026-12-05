import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  getBannerDismissedVersion,
  getSupportedVersion,
  hasSupported,
  markBannerDismissed,
  markSupported,
  markVersionPrompted,
  shouldAutoPrompt,
  shouldShowBanner,
} from './support'

describe('支持作者提示频控', () => {
  beforeEach(() => {
    const store = new Map<string, string>()
    vi.stubGlobal('localStorage', {
      getItem: (key: string) => store.get(key) ?? null,
      setItem: (key: string, value: string) => store.set(key, value),
      removeItem: (key: string) => store.delete(key),
    })
  })

  it('新用户按版本自动提示，同一版本只提示一次', () => {
    expect(shouldAutoPrompt('v1')).toBe(true)
    markVersionPrompted('v1')
    expect(localStorage.getItem('bill.donate_auto_prompt_version')).toBe('v1')
    expect(localStorage.getItem('donate_auto_prompt_version')).toBeNull()
    expect(localStorage.getItem('bill.donate_supported')).toBeNull()
    expect(shouldAutoPrompt('v1')).toBe(false)
    expect(shouldAutoPrompt('v2')).toBe(true)
  })

  it('暂不支持或关闭只抑制当前版本，升级后再提示', () => {
    markVersionPrompted('v1')
    expect(shouldAutoPrompt('v1')).toBe(false)
    expect(shouldAutoPrompt('v2')).toBe(true)
    expect(hasSupported()).toBe(false)
  })

  it('已支持意图永久停止自动提示', () => {
    markSupported('v1')
    expect(localStorage.getItem('bill.donate_supported')).toBe('1')
    expect(localStorage.getItem('bill.donate_supported_version')).toBe('v1')
    expect(shouldAutoPrompt('v1')).toBe(false)
    expect(shouldAutoPrompt('v2')).toBe(false)
  })

  it('迁移本应用旧前缀支持版本，并永久抑制自动提示', () => {
    localStorage.setItem('bill.donate_supported_version', 'old-version')
    expect(getSupportedVersion()).toBe('old-version')
    expect(hasSupported()).toBe(true)
    expect(localStorage.getItem('bill.donate_supported')).toBe('1')
    expect(shouldAutoPrompt('new-version')).toBe(false)
  })

  it('裸 donate_supported_version 不信任、不删除', () => {
    localStorage.setItem('donate_supported_version', 'other-app-version')
    expect(getSupportedVersion()).toBe('')
    expect(hasSupported()).toBe(false)
    expect(shouldAutoPrompt('v1')).toBe(true)
    expect(localStorage.getItem('donate_supported_version')).toBe('other-app-version')
  })

  it('含糊旧键只有伴随本应用支持记录才有效，且不触碰裸键', () => {
    localStorage.setItem('bill.donate_prompt_seen', '1')
    localStorage.setItem('bill.donate_support_seen', '1')
    localStorage.setItem('donate_prompt_seen', '1')
    localStorage.setItem('donate_support_seen', '1')
    localStorage.setItem('support_seen', '1')
    localStorage.setItem('prompt_dismissed', '1')

    expect(hasSupported()).toBe(false)
    expect(localStorage.getItem('bill.donate_prompt_seen')).toBeNull()
    expect(localStorage.getItem('bill.donate_support_seen')).toBeNull()
    expect(localStorage.getItem('donate_prompt_seen')).toBe('1')
    expect(localStorage.getItem('donate_support_seen')).toBe('1')
    expect(localStorage.getItem('support_seen')).toBe('1')
    expect(localStorage.getItem('prompt_dismissed')).toBe('1')
  })

  it('横幅关闭状态按应用前缀和版本保存', () => {
    markBannerDismissed('v1')
    expect(localStorage.getItem('bill.donate_banner_dismissed_version')).toBe('v1')
    expect(localStorage.getItem('donate_banner_dismissed_version')).toBeNull()
    expect(getBannerDismissedVersion()).toBe('v1')
    expect(shouldShowBanner('v1', '', 'v1')).toBe(false)
    expect(shouldShowBanner('v2', '', 'v1')).toBe(true)
  })

  it('历史支持记录不会挡住升级后的横幅', () => {
    expect(shouldShowBanner('v1', 'v1', '')).toBe(false)
    expect(shouldShowBanner('v2', 'v1', '')).toBe(true)
    expect(shouldShowBanner('v2', 'v1', 'v2')).toBe(false)
  })

  it('迁移本应用旧前缀横幅关闭版本', () => {
    localStorage.setItem('bill.donate_banner_seen_version', 'v1')
    expect(getBannerDismissedVersion()).toBe('v1')
    expect(localStorage.getItem('bill.donate_banner_dismissed_version')).toBe('v1')
    expect(localStorage.getItem('bill.donate_banner_seen_version')).toBeNull()
  })

  it('版本号为空时不自动提示', () => {
    expect(shouldAutoPrompt('')).toBe(false)
  })
})
