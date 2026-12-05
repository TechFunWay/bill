<template>
  <div>
    <div v-if="label || $slots.labelRight" class="mb-1 flex items-center justify-between sm:mb-1.5">
      <label v-if="label" class="block text-xs font-medium text-white/75 sm:text-sm">{{ label }}</label>
      <slot name="labelRight" />
    </div>
    <div class="relative group">
      <span
        v-if="$slots.icon"
        class="absolute inset-y-0 left-0 flex items-center pl-2.5 text-white/35 transition-colors group-focus-within:text-brand-300 sm:pl-3.5"
      >
        <slot name="icon" />
      </span>
      <input
        :value="modelValue"
        @input="$emit('update:modelValue', ($event.target as HTMLInputElement).value)"
        :type="inputType"
        :required="required"
        :autocomplete="autocomplete"
        :placeholder="placeholder"
        :autofocus="autofocus || undefined"
        :class="[
          'w-full rounded-lg border border-white/10 bg-white/[0.04] py-1.5 text-base text-white placeholder-white/30 outline-none transition-[color,background-color,border-color,box-shadow] duration-150 focus:border-brand-400/70 focus:bg-white/[0.07] focus:ring-4 focus:ring-brand-500/20 sm:rounded-xl sm:py-3 sm:text-sm',
          $slots.icon ? 'pl-9 sm:pl-11' : 'pl-3 sm:pl-4',
          isPassword ? 'pr-10 sm:pr-11' : 'pr-3 sm:pr-4',
        ]"
      />
      <button
        v-if="isPassword"
        type="button"
        :aria-label="show ? '隐藏密码' : '显示密码'"
        @click="show = !show"
        class="absolute inset-y-0 right-0 flex min-w-10 items-center justify-center text-white/35 transition-colors hover:text-white/70 focus:outline-none focus:ring-2 focus:ring-brand-400 sm:min-w-11"
      >
        <svg v-if="show" class="h-4 w-4 sm:h-5 sm:w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z"/></svg>
        <svg v-else class="h-4 w-4 sm:h-5 sm:w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.88 9.88l-3.29-3.29m7.532 7.532l3.29 3.29M3 3l3.59 3.59m0 0A9.953 9.953 0 0112 5c4.478 0 8.268 2.943 9.543 7a10.025 10.025 0 01-4.132 5.411m0 0L21 21"/></svg>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'

const props = withDefaults(
  defineProps<{
    modelValue: string
    label?: string
    type?: string
    placeholder?: string
    autocomplete?: string
    required?: boolean
    autofocus?: boolean
  }>(),
  { type: 'text', required: false },
)

defineEmits<{ (e: 'update:modelValue', value: string): void }>()

const show = ref(false)
const isPassword = computed(() => props.type === 'password')
const inputType = computed(() => (isPassword.value ? (show.value ? 'text' : 'password') : props.type))
</script>

<style scoped>
/* 图标由父级插槽传入，尺寸统一在这里压，避免每个页面各写一遍。 */
:deep(svg) {
  width: 1rem;
  height: 1rem;
}

@media (min-width: 640px) {
  :deep(svg) {
    width: 1.25rem;
    height: 1.25rem;
  }
}
</style>
