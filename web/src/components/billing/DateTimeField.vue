<template>
  <div class="min-w-0">
    <input
      v-if="useNative"
      :type="mode === 'date' ? 'date' : 'datetime-local'"
      :value="modelValue"
      :required="required"
      :aria-label="ariaLabel"
      class="input-field"
      @input="onNativeInput"
    />
    <template v-else>
      <button
        type="button"
        class="input-field flex min-h-9 w-full items-center justify-between gap-2 text-left"
        :aria-label="ariaLabel || placeholderText"
        aria-haspopup="dialog"
        :aria-expanded="showPicker"
        @click="openPicker"
      >
        <span class="flex min-w-0 items-center gap-2">
          <svg class="h-4 w-4 shrink-0 text-muted-foreground" viewBox="0 0 24 24" fill="none" stroke="currentColor" aria-hidden="true">
            <rect x="3" y="5" width="18" height="16" rx="3" stroke-width="1.8" />
            <path d="M8 3v4M16 3v4M3 10h18" stroke-width="1.8" stroke-linecap="round" />
          </svg>
          <span class="truncate" :class="modelValue ? '' : 'text-muted-foreground'">{{ displayText || placeholderText }}</span>
        </span>
        <svg class="h-4 w-4 shrink-0 text-muted-foreground" viewBox="0 0 24 24" fill="none" stroke="currentColor" aria-hidden="true">
          <path d="m7 10 5 5 5-5" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </button>

      <Modal v-model="showPicker" :title="mode === 'date' ? '选择日期' : '选择日期时间'">
        <div class="space-y-3">
          <div class="flex items-center justify-between gap-2">
            <button type="button" class="icon-button shrink-0" aria-label="上一月" @click="moveMonth(-1)">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" aria-hidden="true"><path d="m14 6-6 6 6 6" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" /></svg>
            </button>
            <div class="flex items-center gap-1">
              <select v-model.number="viewYear" class="min-h-10 rounded-lg border border-input bg-surface px-2 text-sm text-foreground" aria-label="年份">
                <option v-for="year in yearOptions" :key="year" :value="year">{{ year }}年</option>
              </select>
              <select v-model.number="viewMonth" class="min-h-10 rounded-lg border border-input bg-surface px-2 text-sm text-foreground" aria-label="月份">
                <option v-for="month in 12" :key="month" :value="month">{{ month }}月</option>
              </select>
            </div>
            <button type="button" class="icon-button shrink-0" aria-label="下一月" @click="moveMonth(1)">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" aria-hidden="true"><path d="m10 6 6 6-6 6" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" /></svg>
            </button>
          </div>

          <div class="grid grid-cols-7 text-center text-xs text-muted-foreground" aria-hidden="true">
            <span v-for="weekday in weekdays" :key="weekday" class="py-1">{{ weekday }}</span>
          </div>
          <div class="grid grid-cols-7 gap-1">
            <template v-for="(day, index) in calendarCells" :key="index">
              <button
                v-if="day"
                type="button"
                class="min-h-9 rounded-lg text-sm font-medium tabular-nums transition-colors"
                :class="dayClass(day)"
                :aria-label="dayLabel(day)"
                :aria-pressed="isSelectedDay(day)"
                @click="pickDay(day)"
              >{{ day }}</button>
              <span v-else aria-hidden="true"></span>
            </template>
          </div>

          <div v-if="mode === 'datetime'" class="rounded-xl border border-border bg-muted/40 p-3">
            <div class="flex items-center justify-between gap-2">
              <span class="text-sm font-semibold">时间</span>
              <button type="button" class="min-h-8 px-1 text-xs font-semibold text-brand-700 dark:text-accent" @click="useNow">此刻</button>
            </div>
            <div class="mt-2 flex items-center justify-center gap-2">
              <div class="flex items-center gap-1">
                <button type="button" class="icon-button" aria-label="小时减一" @click="stepHour(-1)">−</button>
                <input :value="hourText" inputmode="numeric" maxlength="2" class="min-h-10 w-12 rounded-lg border border-input bg-surface px-1 py-1 text-center font-mono text-base text-foreground outline-none transition-all focus:border-brand-500 focus:ring-2 focus:ring-brand-500/15" aria-label="小时" @input="onTimeInput('hour', $event)" @keydown.enter.prevent="confirm" />
                <button type="button" class="icon-button" aria-label="小时加一" @click="stepHour(1)">+</button>
              </div>
              <span class="font-bold text-muted-foreground">:</span>
              <div class="flex items-center gap-1">
                <button type="button" class="icon-button" aria-label="分钟减一" @click="stepMinute(-1)">−</button>
                <input :value="minuteText" inputmode="numeric" maxlength="2" class="min-h-10 w-12 rounded-lg border border-input bg-surface px-1 py-1 text-center font-mono text-base text-foreground outline-none transition-all focus:border-brand-500 focus:ring-2 focus:ring-brand-500/15" aria-label="分钟" @input="onTimeInput('minute', $event)" @keydown.enter.prevent="confirm" />
                <button type="button" class="icon-button" aria-label="分钟加一" @click="stepMinute(1)">+</button>
              </div>
            </div>
            <p v-if="timeError" role="alert" class="mt-2 text-center text-xs font-semibold text-rose-600">{{ timeError }}</p>
          </div>

          <div class="flex items-center justify-between gap-2 pt-1">
            <button v-if="clearable && modelValue" type="button" class="min-h-9 px-2 text-sm font-semibold text-rose-600" @click="clearValue">清空</button>
            <span v-else></span>
            <div class="flex gap-2">
              <button type="button" class="btn-ghost min-h-9 px-3" @click="showPicker = false">取消</button>
              <button type="button" class="btn-brand min-h-9 px-4" @click="confirm">确定</button>
            </div>
          </div>
        </div>
      </Modal>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import Modal from '../Modal.vue'
import {
  formatDateInput,
  formatDateTimeInput,
  formatLocalInputDisplay,
  monthGrid,
  parseLocalInput,
  parseTimePart,
  shiftMonth,
  stepTimePart,
  type CalendarMode,
} from '../../utils/datetime'

const props = withDefaults(defineProps<{
  modelValue: string
  mode?: CalendarMode
  required?: boolean
  ariaLabel?: string
  placeholder?: string
  clearable?: boolean
}>(), { mode: 'datetime', required: false, clearable: false })

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

// 飞牛 Android 内置网页（WebView）点原生 date/datetime-local 的步进控件会直接闪退，
// 手机/平板一律用自绘月历 + 自有时分加减按钮，不走系统选择器。桌面保留原生输入。
const useNative = (() => {
  if (typeof window === 'undefined') return true
  const finePointer = window.matchMedia('(hover: hover) and (pointer: fine)').matches
  const mobileUA = /Android|iPhone|iPad|iPod|Mobile/i.test(navigator.userAgent)
  return finePointer && !mobileUA
})()

const showPicker = ref(false)
const viewYear = ref(2026)
const viewMonth = ref(1)
const draftYear = ref(2026)
const draftMonth = ref(1)
const draftDay = ref(1)
const hourText = ref('00')
const minuteText = ref('00')
const timeError = ref('')

const pad2 = (value: number) => String(value).padStart(2, '0')
const weekdays = ['一', '二', '三', '四', '五', '六', '日']
const yearOptions = Array.from({ length: 131 }, (_, index) => 1970 + index)

const placeholderText = computed(() => props.placeholder || (props.mode === 'date' ? '选择日期' : '选择日期时间'))
const displayText = computed(() => formatLocalInputDisplay(props.modelValue, props.mode))
const calendarCells = computed(() => monthGrid(viewYear.value, viewMonth.value))

function isSelectedDay(day: number | null) {
  return day !== null && draftYear.value === viewYear.value && draftMonth.value === viewMonth.value && draftDay.value === day
}
function isToday(day: number | null) {
  if (day === null) return false
  const now = new Date()
  return viewYear.value === now.getFullYear() && viewMonth.value === now.getMonth() + 1 && day === now.getDate()
}
function dayClass(day: number | null) {
  if (isSelectedDay(day)) return 'bg-brand-800 font-bold text-white shadow-sm dark:bg-accent dark:text-brand-900'
  if (isToday(day)) return 'bg-brand-50 font-semibold text-brand-800 ring-1 ring-brand-500/40 dark:bg-brand-900/50 dark:text-accent'
  return 'text-foreground hover:bg-muted'
}
function dayLabel(day: number) {
  return `${viewYear.value}年${viewMonth.value}月${day}日`
}

function openPicker() {
  const now = new Date()
  const parsed = parseLocalInput(props.modelValue)
  draftYear.value = parsed?.year ?? now.getFullYear()
  draftMonth.value = parsed?.month ?? now.getMonth() + 1
  draftDay.value = parsed?.day ?? now.getDate()
  hourText.value = pad2(parsed?.hour ?? now.getHours())
  minuteText.value = pad2(parsed?.minute ?? now.getMinutes())
  viewYear.value = draftYear.value
  viewMonth.value = draftMonth.value
  timeError.value = ''
  showPicker.value = true
}

function moveMonth(delta: number) {
  const next = shiftMonth(viewYear.value, viewMonth.value, delta)
  if (next.year < 1970 || next.year > 2100) return
  viewYear.value = next.year
  viewMonth.value = next.month
}

function pickDay(day: number) {
  draftYear.value = viewYear.value
  draftMonth.value = viewMonth.value
  draftDay.value = day
}

function useNow() {
  const now = new Date()
  draftYear.value = now.getFullYear()
  draftMonth.value = now.getMonth() + 1
  draftDay.value = now.getDate()
  hourText.value = pad2(now.getHours())
  minuteText.value = pad2(now.getMinutes())
  viewYear.value = draftYear.value
  viewMonth.value = draftMonth.value
  timeError.value = ''
}

function onTimeInput(which: 'hour' | 'minute', event: Event) {
  const target = event.target as HTMLInputElement
  const digits = target.value.replace(/\D/g, '').slice(0, 2)
  target.value = digits
  if (which === 'hour') hourText.value = digits
  else minuteText.value = digits
  timeError.value = ''
}

function stepHour(delta: number) {
  const current = parseTimePart(hourText.value, 23) ?? 0
  hourText.value = pad2(stepTimePart(current, 24, delta))
  timeError.value = ''
}
function stepMinute(delta: number) {
  const current = parseTimePart(minuteText.value, 59) ?? 0
  minuteText.value = pad2(stepTimePart(current, 60, delta))
  timeError.value = ''
}

function confirm() {
  if (props.mode === 'date') {
    emit('update:modelValue', formatDateInput(draftYear.value, draftMonth.value, draftDay.value))
    showPicker.value = false
    return
  }
  const hour = parseTimePart(hourText.value, 23)
  const minute = parseTimePart(minuteText.value, 59)
  if (hour === null || minute === null) {
    timeError.value = '请输入 0–23 的小时和 0–59 的分钟'
    return
  }
  emit('update:modelValue', formatDateTimeInput(draftYear.value, draftMonth.value, draftDay.value, hour, minute))
  showPicker.value = false
}

function clearValue() {
  emit('update:modelValue', '')
  showPicker.value = false
}

function onNativeInput(event: Event) {
  emit('update:modelValue', (event.target as HTMLInputElement).value)
}
</script>
