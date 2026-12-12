<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="modelValue" class="fixed inset-0 z-50 flex items-end justify-center lg:items-center lg:p-4" @keydown="onKeydown">
        <div
          ref="backdropRef"
          aria-hidden="true"
          class="absolute inset-0 bg-black/55"
          :class="closeOnBackdrop ? 'cursor-pointer' : 'cursor-default'"
          @pointerdown="onBackdropPointerDown"
          @click="onBackdropClick"
        ></div>
        <div
          ref="dialogRef"
          role="dialog"
          aria-modal="true"
          :aria-labelledby="titleId"
          tabindex="-1"
          :style="sheetStyle"
          :class="panelClass"
          class="modal-panel relative w-full overflow-auto bg-surface px-4 pb-4 pt-2 text-foreground shadow-xl outline-none lg:p-6"
        >
          <div class="mx-auto mb-2 h-1 w-9 rounded-full bg-muted-foreground/30 lg:hidden" aria-hidden="true"></div>
          <div class="mb-3 flex min-h-9 items-center justify-between lg:mb-4">
            <h3 :id="titleId" class="text-lg font-bold text-foreground">{{ title }}</h3>
            <div class="flex items-center gap-1">
              <button v-if="maximizable" @click="maximized = !maximized" class="icon-button" :aria-label="maximized ? '还原弹窗' : '最大化弹窗'">
                <svg v-if="!maximized" class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 4h5v5m0-5-7 7M9 20H4v-5m0 5 7-7" /></svg>
                <svg v-else class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 4H4v5m11-5h5v5M9 20H4v-5m11 5h5v-5" /></svg>
              </button>
              <button v-if="closable !== false" @click="handleClose" class="icon-button -mr-2" aria-label="关闭">
                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" /></svg>
              </button>
            </div>
          </div>
          <div>
            <slot />
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

const props = withDefaults(defineProps<{
  modelValue: boolean
  title?: string
  closable?: boolean
  size?: 'default' | 'wide' | 'xl'
  maximizable?: boolean
  closeOnBackdrop?: boolean
}>(), { closable: true, size: 'default', maximizable: false })

const titleId = computed(() => `modal-title-${String(props.title || 'dialog').replace(/\s+/g, '-')}`)
const maximized = ref(false)
// Sizing lives in a single computed so the maximized state can cleanly
// replace the width/height/rounded classes without fighting CSS specificity.
const panelClass = computed(() => {
  if (maximized.value) return ['max-w-none', 'max-h-none', 'h-full', 'rounded-none']
  const width = props.size === 'default' ? 'max-w-lg' : props.size === 'xl' ? 'max-w-7xl' : 'max-w-6xl'
  return [width, 'max-h-[92dvh]', 'rounded-t-[1.5rem]', 'lg:max-h-[90vh]', 'lg:rounded-2xl']
})
const dialogRef = ref<HTMLElement | null>(null)
const backdropRef = ref<HTMLElement | null>(null)
const backdropPressed = ref(false)
let backdropResetTimer = 0

// 手机端点原生日期/时间输入时，软键盘或系统选择器会改变可视视口，底部弹窗面板
// 常在按下与抬起之间位移，抬起的 click 便落到遮罩上。若只凭 click 关闭，记账弹窗
// 就会被误关（粉丝反馈：点日期时间修改，页面自己关闭）。这里只认「按下点确实落在
// 遮罩上」的那次点击；没有指针过程的键盘激活（detail === 0）照常放行。
function onBackdropPointerDown(event: PointerEvent) {
  if (!props.closeOnBackdrop) return
  if (event.button !== 0) return
  backdropPressed.value = true
  window.clearTimeout(backdropResetTimer)
  backdropResetTimer = window.setTimeout(() => { backdropPressed.value = false }, 700)
}

function onBackdropClick(event: MouseEvent) {
  if (!props.closeOnBackdrop) return
  if (!backdropPressed.value) {
    if (event.detail === 0) handleClose()
    return
  }
  backdropPressed.value = false
  window.clearTimeout(backdropResetTimer)
  handleClose()
}

// 原生日期/时间选择器（type=date/time/datetime-local/month/week）打开时，Esc 应先由
// 选择器自己收起，不能顺着键盘事件把记账弹窗一并关掉。
const NATIVE_PICKER_TYPES = new Set(['date', 'time', 'datetime-local', 'month', 'week'])

function onKeydown(event: KeyboardEvent) {
  const target = event.target as HTMLInputElement | null
  // 原生日期/时间输入聚焦时，回车会被表单当成「提交」：手机选择器确认时一旦带上
  // 键盘事件，记账弹窗就会直接保存并关闭，用户以为日期没改成就被关掉了。这里拦掉。
  if (event.key === 'Enter' && target?.tagName === 'INPUT' && NATIVE_PICKER_TYPES.has(target.type)) {
    event.preventDefault()
    return
  }
  if (event.key !== 'Escape') return
  if (target?.tagName === 'INPUT' && NATIVE_PICKER_TYPES.has(target.type)) return
  handleClose()
}

// 手机端键盘弹出时把底部面板抬到键盘上方，避免日期时间等表单控件被键盘盖住；
// 只有 iOS 这类布局视口不随键盘缩小的环境需要补偿，Android 的 innerHeight 会同步缩小。
const kbInset = ref(0)
function measureKeyboard() {
  const vv = window.visualViewport
  kbInset.value = vv ? Math.max(0, Math.round(window.innerHeight - vv.height - vv.offsetTop)) : 0
}
const sheetStyle = computed(() => kbInset.value > 0
  ? { marginBottom: `${kbInset.value}px`, maxHeight: `calc(92dvh - ${kbInset.value}px)` }
  : {})

watch(() => props.modelValue, async value => {
  if (value) {
    maximized.value = false
    measureKeyboard()
    await nextTick()
    dialogRef.value?.focus()
  } else {
    kbInset.value = 0
  }
})

onMounted(() => {
  window.visualViewport?.addEventListener('resize', measureKeyboard)
  window.visualViewport?.addEventListener('scroll', measureKeyboard)
})

onBeforeUnmount(() => {
  window.visualViewport?.removeEventListener('resize', measureKeyboard)
  window.visualViewport?.removeEventListener('scroll', measureKeyboard)
  window.clearTimeout(backdropResetTimer)
})

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
}>()

function handleClose() {
  if (props.closable !== false) {
    emit('update:modelValue', false)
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
.modal-enter-active .modal-panel {
  transition: transform 0.25s cubic-bezier(0.16, 1, 0.3, 1);
}
.modal-leave-active .modal-panel {
  transition: transform 0.15s ease-in;
}
.modal-enter-from .modal-panel,
.modal-leave-to .modal-panel {
  transform: translateY(100%);
}

.modal-panel {
  padding-bottom: max(1.25rem, env(safe-area-inset-bottom));
}

@media (min-width: 1024px) {
  .modal-enter-from .modal-panel,
  .modal-leave-to .modal-panel {
    transform: scale(0.96);
  }
}
</style>
