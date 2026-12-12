<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="modelValue" class="fixed inset-0 z-[70] flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-black/55" aria-hidden="true"></div>
        <div role="dialog" aria-modal="true" aria-labelledby="support-modal-title" class="relative w-full max-w-[320px] rounded-2xl bg-surface text-center text-foreground shadow-xl">
          <button class="icon-button absolute right-2.5 top-2.5" aria-label="关闭" @click="close">
            <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" /></svg>
          </button>

          <div class="px-4 pb-3 pt-4">
            <div class="mx-auto mb-1.5 flex h-10 w-10 items-center justify-center rounded-xl bg-brand-100 text-brand-700 dark:bg-brand-800 dark:text-accent">
              <svg class="h-5 w-5" viewBox="0 0 24 24" fill="currentColor"><path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/></svg>
            </div>
            <h3 id="support-modal-title" class="text-[15px] font-bold text-foreground">你觉得它值多少？</h3>

            <p class="mb-2 mt-1 whitespace-nowrap text-[10px] leading-4 text-muted-foreground">
              按你认可的价值支持，<strong class="text-foreground">不支持也不影响使用，全凭自愿</strong>。
            </p>

            <div class="my-1.5 flex justify-center">
              <div>
                <img
                  :src="qrImage"
                  alt="微信赞赏码"
                  width="200"
                  height="273"
                  class="h-auto w-[200px] cursor-zoom-in rounded-lg border border-border bg-white p-1.5 shadow-card"
                  @click="qrZoom = true"
                  @error="hideOnError"
                />
                <span class="mt-0.5 block text-[10px] text-muted-foreground">微信扫码赞赏 · 点按放大</span>
              </div>
            </div>

            <p class="mt-1.5 whitespace-nowrap text-[9px] leading-3 text-muted-foreground/80">
              已支付可点「已支持」发送一次匿名计数（与支付记录无关）
            </p>
            <p v-if="errorText" class="mt-1.5 text-xs text-rose-500">{{ errorText }}</p>

            <div class="mt-3 flex justify-center gap-2.5">
              <button class="flex-1 rounded-lg px-3 py-1.5 text-[13px] font-semibold text-muted-foreground transition-colors hover:bg-muted" :disabled="sending" @click="close">暂不支持</button>
              <button class="flex flex-1 items-center justify-center gap-1.5 rounded-lg bg-brand-600 px-3 py-1.5 text-[13px] font-semibold text-white shadow-soft transition-opacity hover:opacity-90 disabled:opacity-50" :disabled="sending" @click="confirmSupported">
                <svg v-if="!sending" class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="currentColor"><path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/></svg>
                {{ sending ? '发送中…' : '已支持' }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </Transition>

    <!-- 收款码放大：手机可长按保存或转发，避免在小图上反复扫码 -->
    <div v-if="qrZoom" class="fixed inset-0 z-[80] flex items-center justify-center bg-black/80 p-4">
      <div class="relative w-full max-w-[420px] text-center">
        <button type="button" class="absolute -right-3 -top-3 z-10 flex h-9 w-9 items-center justify-center rounded-full bg-surface text-foreground shadow-card" aria-label="关闭放大收款码" @click="qrZoom = false">
          <svg class="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/></svg>
        </button>
        <img :src="qrImage" alt="微信赞赏码放大图" class="mx-auto w-full max-w-[420px] rounded-xl bg-white p-3 shadow-card" />
        <p class="mt-3 text-xs text-white/85">长按图片可保存或转发，再用微信扫一扫</p>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import request from '../api/request'
import qrImage from '../assets/wechat-qr.png'

const props = defineProps<{
  modelValue: boolean
  // 是否显示底部操作按钮（暂不支持 / 已支持）
  showActions?: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  /** 用户点【暂不支持】或关闭：只记当前版本已提示 */
  dismiss: []
  /** 用户点【已支持】：永久不再自动提示 */
  seen: []
  /** 【已支持】上报成功 */
  supported: []
}>()

const sending = ref(false)
const errorText = ref('')
const qrZoom = ref(false)

// 主弹窗关闭时一并收起放大层，避免下次打开时残留
watch(() => props.modelValue, visible => {
  if (!visible) qrZoom.value = false
})

const close = () => {
  emit('dismiss')
  emit('update:modelValue', false)
}

const hideOnError = (e: Event) => {
  const img = e.currentTarget as HTMLImageElement
  img.style.display = 'none'
}

// 【已支持】先通知父组件永久记住，再发送匿名支持计数
const confirmSupported = async () => {
  emit('seen')
  sending.value = true
  errorText.value = ''
  let ok = false
  try {
    const res = await request.post('/api/donate/support')
    ok = res.data?.data?.ok === true
  } catch {
    ok = false
  }
  sending.value = false
  if (ok) {
    emit('supported')
    emit('update:modelValue', false)
  } else {
    errorText.value = '发送失败，请稍后重试（不影响你的支持 ❤）'
  }
}
</script>

<style scoped>
.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.2s ease;
}
.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}
</style>
