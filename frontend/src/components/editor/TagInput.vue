<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import TagChip from '../common/TagChip.vue'
import { tagColor } from '../../utils/noteDisplay'
import type { TagInputEmits, TagInputProps } from './TagInput.types'

const props = defineProps<TagInputProps>()
const emit = defineEmits<TagInputEmits>()

const input = ref<HTMLInputElement | null>(null)
const host = computed<HTMLElement | string>(
  () => input.value?.closest('dialog') ?? 'body',
)
const draft = ref('')
const focused = ref(false)
const active = ref(0)
const width = ref(0)
const position = ref({ left: '0px', top: '0px' })

const choices = computed(() => {
  const text = draft.value.trim().toLocaleLowerCase()
  if (!focused.value || !text) return []
  const counts = new Map(props.known)
  return [...counts.keys()]
    .filter(
      (tag) =>
        !props.tags.includes(tag) && tag.toLocaleLowerCase().includes(text),
    )
    .sort(
      (a, b) =>
        Number(!b.toLocaleLowerCase().startsWith(text)) -
          Number(!a.toLocaleLowerCase().startsWith(text)) ||
        (counts.get(b) ?? 0) - (counts.get(a) ?? 0) ||
        a.localeCompare(b),
    )
    .slice(0, 8)
})

const measure = document.createElement('canvas').getContext('2d')

function size() {
  const element = input.value
  if (!element || !focused.value) {
    width.value = 0
    return
  }
  const style = getComputedStyle(element)
  if (measure)
    measure.font = `${style.fontWeight} ${style.fontSize} ${style.fontFamily}`
  width.value = Math.ceil(
    (measure?.measureText(draft.value || element.placeholder).width ?? 0) + 6,
  )
}

function place() {
  const rect = input.value?.getBoundingClientRect()
  if (!rect) return
  position.value = {
    left: `${Math.round(Math.min(rect.left - 10, innerWidth - 200))}px`,
    top: `${Math.round(rect.bottom + 6)}px`,
  }
}

function change(tags: string[]) {
  emit('change', [...new Set(tags)])
}

function add(value: string) {
  const tag = value.trim()
  draft.value = ''
  if (tag && !props.tags.includes(tag)) change([...props.tags, tag])
  void nextTick(() => {
    input.value?.focus()
    size()
  })
}

function onInput() {
  active.value = 0
  size()
  void nextTick(place)
}

function onKeyDown(event: KeyboardEvent) {
  if (event.isComposing) return
  if (
    (event.key === 'ArrowDown' || event.key === 'ArrowUp') &&
    choices.value.length
  ) {
    event.preventDefault()
    const step = event.key === 'ArrowDown' ? 1 : -1
    active.value =
      (active.value + step + choices.value.length) % choices.value.length
  } else if (
    event.key === 'Enter' ||
    (event.key === 'Tab' && choices.value.length)
  ) {
    event.preventDefault()
    add(choices.value[active.value] ?? draft.value)
  } else if (event.key === ',') {
    event.preventDefault()
    add(draft.value)
  } else if (event.key === 'Backspace' && !draft.value) {
    if (props.tags.length) change(props.tags.slice(0, -1))
  } else if (event.key === 'Escape') {
    event.preventDefault()
    if (choices.value.length) {
      draft.value = ''
    } else {
      draft.value = ''
      input.value?.blur()
    }
  }
}

function onFocus() {
  focused.value = true
  void nextTick(size)
}

function onBlur() {
  if (draft.value.trim()) add(draft.value)
  focused.value = false
  draft.value = ''
  width.value = 0
}
</script>

<template>
  <div class="tags-row">
    <div v-if="tags.length" id="noteTagPills" aria-label="Note tags">
      <TagChip
        v-for="tag in tags"
        :key="tag"
        :tag="tag"
        removable
        @remove="change(tags.filter((value) => value !== $event))"
      />
    </div>
    <label id="noteTagsLabel" for="noteTags" title="Add tag">Add Tags</label>
    <input
      id="noteTags"
      ref="input"
      v-model="draft"
      placeholder="Add Tags"
      aria-label="Add tag"
      role="combobox"
      aria-autocomplete="list"
      aria-controls="tagSuggestions"
      :aria-expanded="choices.length > 0"
      :aria-activedescendant="
        choices.length ? `tagSuggestion-${active}` : undefined
      "
      autocomplete="off"
      :spellcheck="false"
      :style="{ width: `${width}px` }"
      @focus="onFocus"
      @blur="onBlur"
      @input="onInput"
      @keydown="onKeyDown"
    />
    <Teleport :to="host">
      <div
        v-if="choices.length"
        id="tagSuggestions"
        class="dn-select-panel dn-select-menu-panel tag-suggestions"
        role="listbox"
        aria-label="Tag suggestions"
        :style="position"
      >
        <div
          v-for="(tag, index) in choices"
          :id="`tagSuggestion-${index}`"
          :key="tag"
          class="dn-select-option"
          :class="{ active: index === active }"
          role="option"
          :aria-selected="index === active"
          @pointerdown.prevent="add(tag)"
          @pointermove="active = index"
        >
          <span
            class="status-mark tag-suggestion-dot"
            aria-hidden="true"
            :style="{ '--label-color': tagColor(tag) }"
          ></span>
          <span class="dn-select-label">{{ tag }}</span>
        </div>
      </div>
    </Teleport>
  </div>
</template>
