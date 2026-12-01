import { flushPromises, mount } from '@vue/test-utils'
import { ref } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import ModelPlazaView from '../ModelPlazaView.vue'

const { auth, app } = vi.hoisted(() => ({
  auth: { isAuthenticated: false },
  app: { fetchPublicSettings: vi.fn() },
}))
// The page imports AppLayout / PlazaNavBar, whose dependency chain sets up the real i18n;
// keep the real module and only replace useI18n.
vi.mock('vue-i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-i18n')>()),
  useI18n: () => ({ t: (key: string) => key, locale: ref('zh') }),
}))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/stores/app', () => ({ useAppStore: () => app }))

const EMBED_ORIGIN = 'https://www.pigcode.ai'
const mounted: ReturnType<typeof mount>[] = []

function render() {
  const wrapper = mount(ModelPlazaView, {
    attachTo: document.body,
    global: {
      stubs: {
        AppLayout: { template: '<div data-testid="app-layout"><slot /></div>' },
        PlazaNavBar: true,
      },
    },
  })
  mounted.push(wrapper)
  return wrapper
}

function postHeight(source: MessageEventSource | null, height: number, origin = EMBED_ORIGIN) {
  window.dispatchEvent(
    new MessageEvent('message', { origin, source, data: { type: 'pigcode-pricing-height', height } }),
  )
}

beforeEach(() => {
  vi.useFakeTimers()
  auth.isAuthenticated = false
  app.fetchPublicSettings.mockReset()
})

afterEach(() => {
  mounted.splice(0).forEach((wrapper) => wrapper.unmount())
  vi.useRealTimers()
  document.body.innerHTML = ''
})

describe('ModelPlazaView embed', () => {
  it.each([false, true])('keeps the iframe mounted after the load timeout and shows it once it loads (signed in: %s)', async (signedIn) => {
    auth.isAuthenticated = signedIn
    const wrapper = render()
    await flushPromises()

    vi.advanceTimersByTime(8000)
    await flushPromises()

    // Timed out before the frame loaded: the timeout panel replaces the skeleton,
    // but the iframe stays in the page so a slow load can still finish.
    expect(wrapper.text()).toContain('modelPlaza.embed.loadTimeout')
    const frame = wrapper.find('iframe')
    expect(frame.exists()).toBe(true)
    expect(frame.classes()).toContain('opacity-0')

    await frame.trigger('load')
    expect(wrapper.text()).not.toContain('modelPlaza.embed.loadTimeout')
    expect(wrapper.get('iframe').classes()).toContain('opacity-100')
    // Loaded but no height handshake yet: the fallback bar offers retry / open in a new tab.
    expect(wrapper.text()).toContain('modelPlaza.embed.fallbackHint')
  })

  it('accepts height messages only from its own iframe', async () => {
    const wrapper = render()
    await flushPromises()
    const frame = wrapper.get('iframe')
    await frame.trigger('load')
    const own = (frame.element as HTMLIFrameElement).contentWindow
    expect(own).not.toBeNull()

    // Another window on the same origin (e.g. the website opened in another tab).
    postHeight(window, 1234)
    await flushPromises()
    expect((frame.element as HTMLIFrameElement).style.height).not.toBe('1234px')

    // Right window, wrong origin.
    postHeight(own, 1234, 'https://attacker.example')
    await flushPromises()
    expect((frame.element as HTMLIFrameElement).style.height).not.toBe('1234px')

    postHeight(own, 1234)
    await flushPromises()
    expect((frame.element as HTMLIFrameElement).style.height).toBe('1234px')
  })

  it('clears the timeout state once its iframe reports a height', async () => {
    const wrapper = render()
    await flushPromises()
    const frame = wrapper.get('iframe')
    await frame.trigger('load')
    vi.advanceTimersByTime(8000)
    await flushPromises()
    expect(wrapper.text()).toContain('modelPlaza.embed.fallbackHint')

    postHeight((frame.element as HTMLIFrameElement).contentWindow, 900)
    await flushPromises()
    expect(wrapper.text()).not.toContain('modelPlaza.embed.fallbackHint')
    expect((frame.element as HTMLIFrameElement).style.height).toBe('900px')
  })
})
