<script setup lang="ts">
import { useLibrary } from '../../composables/useLibrary'
import { useTemplates } from '../../composables/useTemplates'
import { computed, ref, reactive } from 'vue'
import { useModalStore } from '../../stores/modalStore'
import type { TemplateEntry } from '../../types/templates'
import MarkdownView from '../common/MarkdownView.vue'
import ModalForm from './ModalForm.vue'

const store = reactive({ ...useLibrary(), ...useTemplates() })
const modal = useModalStore()
const query = ref('')
const selected = ref<TemplateEntry | null>(null)

const matches = computed(() => {
  const text = query.value.trim().toLocaleLowerCase()
  return text
    ? store.pickerTemplates.filter((template) =>
        `${template.title} ${template.body} ${template.meta?.description ?? ''}`
          .toLocaleLowerCase()
          .includes(text),
      )
    : store.pickerTemplates
})
const groupOf = (template: TemplateEntry) =>
  template.custom ? 'Custom' : template.category || 'Built-in'

function use(template: TemplateEntry) {
  modal.close()
  void store.createNote(template)
}

function remove(template: TemplateEntry) {
  modal.open({ kind: 'removeTemplate', templateId: template.id })
}
</script>

<template>
  <ModalForm
    title="New note from template"
    icon="layout-template"
    :form="false"
    @close="modal.close()"
  >
    <div class="template-picker">
      <input
        id="templatePickerSearch"
        v-model="query"
        class="template-picker-search"
        type="search"
        data-autofocus
        placeholder="Filter templates"
        aria-label="Filter templates"
      />
      <div class="template-picker-list">
        <template v-for="(template, index) in matches" :key="template.id">
          <div
            v-if="
              index === 0 || groupOf(matches[index - 1]) !== groupOf(template)
            "
            class="template-picker-group"
          >
            {{ groupOf(template) }}
          </div>
          <button
            type="button"
            class="template-picker-item"
            :class="{ selected: selected?.id === template.id }"
            @click="selected = template"
          >
            <span class="template-picker-item-title">
              <span
                v-if="template.status === 'active'"
                class="template-status-mark"
                title="Active"
                aria-label="Active"
              ></span
              >{{ template.title || 'Untitled template' }}
            </span>
            <span
              v-if="template.meta?.description || template.custom"
              class="template-picker-item-desc"
              >{{ template.meta?.description || 'Custom template' }}</span
            >
          </button>
        </template>
        <p v-if="!matches.length" class="sidebar-no-results">
          No matching templates
        </p>
      </div>
      <div class="template-picker-preview">
        <p v-if="!selected" class="dialog-hint">
          Select a template to preview its content.
        </p>
        <template v-else>
          <div class="template-picker-preview-head">
            <strong>{{ selected.title || 'Untitled template' }}</strong>
            <p v-if="selected.meta?.description" class="dialog-hint">
              {{ selected.meta.description }}
            </p>
          </div>
          <MarkdownView :source="selected.body" />
          <div class="workspace-actions template-picker-actions">
            <button type="button" class="primary" @click="use(selected)">
              Use template
            </button>
            <button
              v-if="selected.custom"
              type="button"
              class="danger"
              @click="remove(selected)"
            >
              Remove
            </button>
          </div>
        </template>
      </div>
    </div>
  </ModalForm>
</template>
