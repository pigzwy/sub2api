<template>
  <Teleport to="body">
    <Transition name="modal">
      <div
        v-if="open"
        class="fixed inset-0 z-50 flex items-center justify-center bg-[#0a0f1a]/55 p-4 backdrop-blur-md dark:bg-black/70"
        data-testid="recharge-checkout-dialog"
        role="dialog"
        aria-modal="true"
        :aria-label="t('payment.selectPaymentMethod')"
        @click.self="emit('close')"
      >
        <div
          class="relative w-full max-w-[440px] overflow-hidden rounded-[22px] border border-[#e7e5e0] bg-white shadow-[0_24px_64px_-16px_rgba(32,31,26,0.22),0_4px_16px_-4px_rgba(32,31,26,0.06)] dark:border-dark-700 dark:bg-dark-800 dark:shadow-[0_28px_72px_-16px_rgba(0,0,0,0.65)]"
        >
          <!-- Header -->
          <div class="flex items-center justify-between border-b border-[#efede8] px-6 py-4 dark:border-dark-700/80">
            <h3 class="text-base font-semibold tracking-[-0.01em] text-[#201f1a] dark:text-white">
              {{ t('payment.selectPaymentMethod') }}
            </h3>
            <button
              type="button"
              class="inline-flex h-8 w-8 items-center justify-center rounded-full text-[#858177] transition-colors hover:bg-[#f3f2ee] hover:text-[#201f1a] dark:text-slate-400 dark:hover:bg-white/[0.08] dark:hover:text-white"
              :aria-label="t('common.close')"
              @click="emit('close')"
            >
              <Icon name="x" size="sm" />
            </button>
          </div>

          <!-- Body -->
          <div class="space-y-5 px-6 py-5">
            <!-- Order / Amount Summary Card -->
            <div class="relative overflow-hidden rounded-2xl border border-[#e7e5e0] bg-[#fafaf8] px-5 py-4 dark:border-dark-700 dark:bg-[#0c1322]">
              <span aria-hidden="true" class="pointer-events-none absolute inset-y-0 left-0 w-[3px] bg-[#e8a825]" />
              <div class="flex items-center justify-between gap-2">
                <p class="text-xs font-medium text-[#6e6b62] dark:text-slate-400">{{ t('payment.paymentInfo') }}</p>
                <span
                  v-if="currency && !quoteLoading"
                  class="inline-flex items-center rounded-md border border-[#e7e5e0] bg-white px-2 py-0.5 font-mono text-[11px] font-semibold tracking-wide text-[#57534a] dark:border-dark-600 dark:bg-dark-800 dark:text-slate-300"
                >
                  {{ currency.toUpperCase() }}
                </span>
              </div>

              <div v-if="quoteLoading" class="mt-3 space-y-2.5">
                <div class="h-9 w-36 animate-pulse rounded-lg bg-[#e7e5e0] dark:bg-dark-700" />
                <p class="text-xs text-[#6e6b62] dark:text-slate-400">{{ t('payment.quoteLoading') }}</p>
              </div>
              <template v-else>
                <p
                  v-if="payAmountLabel"
                  class="mt-2.5 text-[2.125rem] font-bold leading-none tabular-nums tracking-[-0.03em] text-[#201f1a] dark:text-white"
                >
                  {{ payAmountLabel }}
                </p>

                <div
                  :class="[
                    'border-t border-dashed border-[#e4e1d9] pt-3 dark:border-dark-700/90',
                    payAmountLabel ? 'mt-3.5' : 'mt-2.5',
                  ]"
                >
                  <div class="flex flex-wrap items-center justify-between gap-2 text-sm">
                    <span class="font-medium tabular-nums text-[#57534a] dark:text-slate-300">
                      {{ t('payment.creditedBalance') }} {{ creditAmountLabel }}
                    </span>
                    <span
                      v-if="extraBonusLabel"
                      data-testid="extra-bonus"
                      class="inline-flex items-center rounded-full border border-[#e8a825]/35 bg-[#e8a825]/10 px-2.5 py-0.5 text-xs font-semibold tabular-nums text-[#8a5f0a] dark:border-[#e8a825]/35 dark:bg-[#e8a825]/15 dark:text-[#f5ca64]"
                    >
                      {{ t('payment.extraBonus', { amount: extraBonusLabel }) }}
                    </span>
                  </div>

                  <div
                    v-if="feeRate > 0 || fxRateLabel || multiplier !== 1"
                    class="mt-2 space-y-1 text-xs tabular-nums text-[#6e6b62] dark:text-slate-400"
                  >
                    <p v-if="feeRate > 0" class="flex items-center justify-between gap-2">
                      <span>{{ t('payment.fee') }} ({{ feeRate }}%)</span>
                      <span class="font-medium text-[#454339] dark:text-slate-300">{{ feeAmountLabel }}</span>
                    </p>
                    <p v-if="fxRateLabel">{{ fxRateLabel }}</p>
                    <p v-if="multiplier !== 1">
                      {{ t('payment.rechargeRatePreview', { currency, usd: multiplier.toFixed(2) }) }}
                    </p>
                  </div>
                </div>
              </template>
            </div>

            <!-- Currency Lane Segmented Switch -->
            <div
              v-if="showLaneToggle"
              class="grid grid-cols-2 gap-1 rounded-xl border border-[#e7e5e0] bg-[#f3f2ee] p-1 dark:border-dark-700 dark:bg-[#0a0f1a]"
            >
              <button
                type="button"
                data-testid="pay-lane-rmb"
                :disabled="submitting"
                class="inline-flex items-center justify-center gap-1.5 rounded-lg px-3 py-2 text-sm transition-all duration-150 disabled:cursor-not-allowed disabled:opacity-50"
                :class="lane === 'rmb'
                  ? 'bg-white font-semibold text-[#201f1a] shadow-[0_1px_3px_rgba(32,31,26,0.08),0_0_0_1px_rgba(32,31,26,0.04)] dark:bg-[#1a2438] dark:text-white dark:shadow-[0_1px_3px_rgba(0,0,0,0.35),inset_0_1px_0_rgba(255,255,255,0.06)]'
                  : 'font-medium text-[#6e6b62] hover:text-[#201f1a] dark:text-slate-400 dark:hover:text-slate-200'"
                @click="emit('update:lane', 'rmb')"
              >
                <span
                  aria-hidden="true"
                  class="inline-flex h-4 w-4 shrink-0 items-center justify-center rounded-full bg-[#e8a825]/15 font-mono text-[10px] font-bold text-[#8a5f0a] dark:bg-[#e8a825]/20 dark:text-[#f5ca64]"
                >¥</span>
                <span>{{ t('payment.rmbPay') }}</span>
              </button>
              <button
                type="button"
                data-testid="pay-lane-usdt"
                :disabled="submitting"
                class="inline-flex items-center justify-center gap-1.5 rounded-lg px-3 py-2 text-sm transition-all duration-150 disabled:cursor-not-allowed disabled:opacity-50"
                :class="lane === 'usdt'
                  ? 'bg-white font-semibold text-[#201f1a] shadow-[0_1px_3px_rgba(32,31,26,0.08),0_0_0_1px_rgba(32,31,26,0.04)] dark:bg-[#1a2438] dark:text-white dark:shadow-[0_1px_3px_rgba(0,0,0,0.35),inset_0_1px_0_rgba(255,255,255,0.06)]'
                  : 'font-medium text-[#6e6b62] hover:text-[#201f1a] dark:text-slate-400 dark:hover:text-slate-200'"
                @click="emit('update:lane', 'usdt')"
              >
                <span
                  aria-hidden="true"
                  class="inline-flex h-4 w-4 shrink-0 items-center justify-center rounded-full bg-emerald-500/15 font-mono text-[10px] font-bold text-emerald-700 dark:bg-emerald-400/15 dark:text-emerald-300"
                >₮</span>
                <span>{{ t('payment.usdtPay') }}</span>
              </button>
            </div>

            <!-- Payment Methods -->
            <div>
              <p class="mb-2.5 text-xs font-semibold uppercase tracking-[0.04em] text-[#6e6b62] dark:text-slate-400">
                {{ t('payment.paymentMethod') }}
              </p>
              <div
                v-if="visibleMethods.length === 0"
                class="rounded-xl border border-dashed border-[#d8d5cf] bg-[#fafaf8] px-4 py-6 text-center text-sm text-[#6e6b62] dark:border-dark-600 dark:bg-[#0c1322] dark:text-slate-400"
              >
                {{ lane === 'usdt' ? t('payment.noUsdtMethods') : t('payment.amountNoMethod') }}
              </div>
              <div v-else class="space-y-2.5">
                <button
                  v-for="method in visibleMethods"
                  :key="method.type"
                  type="button"
                  :data-testid="`checkout-method-${method.type}`"
                  data-surface="transparent"
                  :disabled="!method.available || submitting || quoteLoading"
                  :class="CHECKOUT_METHOD_BUTTON_CLASS"
                  @click="payWithMethod(method)"
                >
                  <span
                    v-if="submitting && selected === method.type"
                    class="flex w-full items-center justify-center gap-2 py-1 text-sm font-medium text-[#201f1a] dark:text-white"
                  >
                    <span class="h-4 w-4 animate-spin rounded-full border-2 border-current border-t-transparent"></span>
                    {{ t('common.processing') }}
                  </span>
                  <template v-else>
                    <span class="flex min-w-0 items-center gap-3.5">
                      <span
                        class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-[#efede8] bg-[#fafaf8] transition-colors group-hover:border-[#e7e5e0] group-hover:bg-white dark:border-white/10 dark:bg-white/[0.05] dark:group-hover:border-white/15"
                      >
                        <img :src="methodIcon(method.type)" :alt="methodLabel(method)" class="h-6 w-6 object-contain" />
                      </span>
                      <span class="min-w-0">
                        <span class="block truncate text-[15px] font-semibold leading-snug text-[#201f1a] dark:text-white">
                          {{ methodLabel(method) }}
                        </span>
                        <span
                          v-if="method.fee_rate > 0"
                          class="mt-0.5 block text-xs font-normal tabular-nums text-[#6e6b62] dark:text-slate-400"
                        >
                          {{ t('payment.fee') }} {{ method.fee_rate }}%
                        </span>
                      </span>
                    </span>
                    <span
                      aria-hidden="true"
                      :class="[
                        'flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-[#f3f2ee] text-[#57534a] transition-all duration-150 dark:bg-white/[0.06] dark:text-slate-300',
                        method.available && !submitting && !quoteLoading
                          ? 'group-hover:translate-x-0.5 group-hover:bg-[#201f1a] group-hover:text-[#fafaf8] dark:group-hover:bg-[#f8fafc] dark:group-hover:text-[#0a0f1a]'
                          : '',
                      ]"
                    >
                      <svg class="h-3.5 w-3.5" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                        <path d="M6 3.5 10.5 8 6 12.5" />
                      </svg>
                    </span>
                  </template>
                </button>
              </div>
            </div>

            <!-- Error Callout -->
            <p
              v-if="error"
              class="rounded-xl border border-amber-300/60 bg-amber-50/90 px-3.5 py-2.5 text-xs leading-relaxed text-amber-900 dark:border-amber-400/25 dark:bg-amber-400/10 dark:text-amber-200"
            >
              {{ error }}
            </p>
          </div>

          <!-- Footer: Accepted Brands -->
          <div
            v-if="supportedBrands.length > 0"
            data-testid="supported-methods"
            :data-lane="lane"
            class="flex flex-wrap items-center justify-center gap-2 border-t border-[#efede8] bg-[#fafaf8] px-6 py-3.5 text-xs font-medium text-[#6e6b62] dark:border-dark-700/80 dark:bg-[#0c1322] dark:text-slate-400"
          >
            <span class="mr-0.5 text-[11px] font-medium text-[#858177] dark:text-slate-400">
              {{ t('payment.supportedMethods') }}
            </span>
            <span
              v-for="brand in supportedBrands"
              :key="brand.alt"
              :class="brand.chipClass"
              :title="brand.alt"
            >
              <img
                :src="brand.src"
                :alt="brand.alt"
                :class="brand.class"
              />
            </span>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { isBuiltInAlipayMethod, isBuiltInWxpayMethod } from './providerConfig'
import type { PaymentMethodOption } from './PaymentMethodSelector.vue'
import type { PaymentMethodLane } from './rechargePackages'
import alipayIcon from '@/assets/icons/alipay.svg'
import wxpayIcon from '@/assets/icons/wxpay.svg'
import stripeIcon from '@/assets/icons/stripe.svg'
import airwallexIcon from '@/assets/icons/airwallex.svg'
import infiniIcon from '@/assets/icons/infini.svg'
import paymentIcon from '@/assets/icons/payment.svg'
import alipayMark from '@/assets/icons/alipay-mark.svg'
import wechatMark from '@/assets/icons/wechat-mark.svg'
import visaIcon from '@/assets/icons/visa.svg'
import mastercardIcon from '@/assets/icons/mastercard.svg'
import applePayIcon from '@/assets/icons/apple-pay.svg'
import dollarIcon from '@/assets/icons/dollar.svg'
import bnbIcon from '@/assets/icons/bsc.svg'
import arbitrumIcon from '@/assets/icons/arbitrum.svg'
import ethereumIcon from '@/assets/icons/ethereum.svg'
import solanaIcon from '@/assets/icons/solana.svg'
import tronIcon from '@/assets/icons/tron.svg'
import baseIcon from '@/assets/icons/base.svg'

const CHECKOUT_METHOD_BUTTON_CLASS = [
  'group relative flex w-full items-center justify-between gap-3 rounded-2xl border border-[#e7e5e0]',
  'bg-transparent px-4 py-3.5 text-left text-[15px] font-semibold text-[#201f1a] shadow-none',
  'transition-all duration-150 hover:border-[#201f1a]/35 hover:bg-[#fafaf8] hover:shadow-[0_6px_18px_-8px_rgba(32,31,26,0.16)]',
  'active:scale-[0.99] focus:outline-none focus-visible:ring-2 focus-visible:ring-[#e8a825]/45 focus-visible:ring-offset-2',
  'disabled:cursor-not-allowed disabled:opacity-50 disabled:hover:border-[#e7e5e0] disabled:hover:bg-transparent disabled:hover:shadow-none',
  'dark:border-dark-600/90 dark:text-white dark:hover:border-white/25 dark:hover:bg-white/[0.04] dark:focus-visible:ring-offset-dark-800',
  'dark:disabled:hover:border-dark-600/90 dark:disabled:hover:bg-transparent',
].join(' ')

const BRAND_CHIP_CLASS =
  'inline-flex h-[26px] w-[42px] items-center justify-center rounded-[6px] border border-[#e4e1d9] bg-white shadow-[0_1px_2px_rgba(32,31,26,0.04)] dark:border-white/15 dark:bg-[#f8fafc]'

const props = defineProps<{
  open: boolean
  payAmountLabel: string
  creditAmountLabel: string
  extraBonusLabel?: string
  feeAmountLabel: string
  feeRate: number
  multiplier: number
  currency: string
  selected: string
  lane: PaymentMethodLane
  rmbMethods: PaymentMethodOption[]
  usdtMethods: PaymentMethodOption[]
  submitting: boolean
  error?: string
  quoteLoading?: boolean
  fxRateLabel?: string
}>()

const emit = defineEmits<{
  close: []
  select: [type: string]
  confirm: [type: string]
  'update:lane': [lane: PaymentMethodLane]
}>()

const { t } = useI18n()

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && props.open && !props.submitting) {
    emit('close')
  }
}

watch(
  () => props.open,
  (isOpen) => {
    if (typeof window === 'undefined') return
    if (isOpen) {
      window.addEventListener('keydown', onKeydown)
    } else {
      window.removeEventListener('keydown', onKeydown)
    }
  },
  { immediate: true },
)

onUnmounted(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener('keydown', onKeydown)
  }
})

const showLaneToggle = computed(() => props.rmbMethods.length > 0 && props.usdtMethods.length > 0)
const visibleMethods = computed(() => (props.lane === 'usdt' ? props.usdtMethods : props.rmbMethods))
const rmbBrands = [
  { src: alipayMark, alt: 'Alipay', class: 'h-[17px] w-[17px] object-contain', chipClass: BRAND_CHIP_CLASS },
  { src: wechatMark, alt: 'WeChat Pay', class: 'h-[17px] w-[17px] object-contain', chipClass: BRAND_CHIP_CLASS },
  { src: visaIcon, alt: 'Visa', class: 'h-[11px] w-auto object-contain', chipClass: BRAND_CHIP_CLASS },
  { src: mastercardIcon, alt: 'Mastercard', class: 'h-[15px] w-auto object-contain', chipClass: BRAND_CHIP_CLASS },
  { src: applePayIcon, alt: 'Apple Pay', class: 'h-[13.5px] w-auto object-contain', chipClass: BRAND_CHIP_CLASS },
  { src: dollarIcon, alt: 'USD', class: 'h-[13px] w-auto object-contain', chipClass: BRAND_CHIP_CLASS },
]
const usdtBrands = [
  { src: bnbIcon, alt: 'BNB', class: 'h-[17px] w-[17px] object-contain', chipClass: BRAND_CHIP_CLASS },
  { src: arbitrumIcon, alt: 'Arbitrum', class: 'h-[18px] w-[18px] object-contain', chipClass: BRAND_CHIP_CLASS },
  { src: ethereumIcon, alt: 'Ethereum', class: 'h-[18px] w-[18px] object-contain', chipClass: BRAND_CHIP_CLASS },
  { src: solanaIcon, alt: 'Solana', class: 'h-[13px] w-auto object-contain', chipClass: BRAND_CHIP_CLASS },
  { src: tronIcon, alt: 'TRON', class: 'h-[17px] w-[17px] object-contain', chipClass: BRAND_CHIP_CLASS },
  { src: baseIcon, alt: 'Base', class: 'h-[16px] w-[16px] object-contain', chipClass: BRAND_CHIP_CLASS },
]
const supportedBrands = computed(() => {
  const types = new Set(visibleMethods.value.map((method) => method.type.toLowerCase()))
  const hasStripe = types.has('stripe')
  if (props.lane === 'usdt') {
    return types.size === 0 ? [] : usdtBrands
  }
  return rmbBrands.filter((brand) => {
    if (brand.alt === 'Alipay') return hasStripe || [...types].some(isBuiltInAlipayMethod)
    if (brand.alt === 'WeChat Pay') return hasStripe || [...types].some(isBuiltInWxpayMethod)
    if (['Visa', 'Mastercard', 'Apple Pay'].includes(brand.alt)) return hasStripe
    if (brand.alt === 'USD') return hasStripe || types.has('airwallex')
    return false
  })
})

function payWithMethod(method: PaymentMethodOption) {
  if (!method.available || props.submitting || props.quoteLoading) return
  emit('select', method.type)
  emit('confirm', method.type)
}

function methodLabel(method: PaymentMethodOption): string {
  return method.display_name || t(`payment.methods.${method.type}`, method.type)
}

function methodIcon(type: string): string {
  if (isBuiltInAlipayMethod(type)) return alipayIcon
  if (isBuiltInWxpayMethod(type)) return wxpayIcon
  if (type === 'airwallex') return airwallexIcon
  if (type === 'infini') return infiniIcon
  if (type === 'stripe') return stripeIcon
  return paymentIcon
}
</script>
