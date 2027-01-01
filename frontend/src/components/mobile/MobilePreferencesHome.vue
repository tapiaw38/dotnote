<script setup lang="ts">
import { computed, onMounted, reactive } from 'vue'
import { useAccount } from '../../composables/useAccount'
import { useAi } from '../../composables/useAi'
import { useCloudSync } from '../../composables/useCloudSync'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { usePlatform } from '../../composables/usePlatform'
import { useSettings } from '../../composables/useSettings'
import { useUiStore } from '../../stores/uiStore'
import UiIcon from '../common/UiIcon.vue'
import type { MobilePreferencesHomeEmits } from './MobilePreferencesHome.types'

const emit = defineEmits<MobilePreferencesHomeEmits>()
const { has } = usePlatform()
const ui = useUiStore()
const account = reactive(useAccount())
const ai = reactive(useAi())
const sync = reactive(useCloudSync())
const library = reactive({
  ...useLibrary(),
  ...useSettings(),
  ...useNoteList(),
})
const notebook = computed(
  () =>
    library.notebooks.find((item) => item.id === library.defaultNotebook)
      ?.name ?? 'Unfiled',
)
const groups = computed(() =>
  [
    {
      title: 'Defaults',
      rows: [
        {
          id: 'notes',
          label: 'Notebook',
          icon: 'notebook',
          value: notebook.value,
          available: has('LibraryAPI'),
        },
        {
          id: 'notes',
          label: 'Sort notes',
          icon: 'arrow-down-up',
          value: '',
          available: has('LibraryAPI'),
        },
      ],
    },
    {
      title: 'Appearance',
      rows: [
        {
          id: 'appearance',
          label: 'UI theme',
          icon: 'palette',
          value:
            ui.theme === 'system'
              ? 'System'
              : ui.theme === 'dark'
                ? 'Dark'
                : 'Light',
          available: true,
        },
        {
          id: 'editor',
          label: 'Text size / editor',
          icon: 'pencil',
          value: '',
          available: has('SettingsAPI'),
        },
      ],
    },
    {
      title: 'Editor',
      rows: [
        {
          id: 'editor',
          label: 'Editing',
          icon: 'square-pen',
          value: '',
          available: has('SettingsAPI'),
        },
        {
          id: 'preview',
          label: 'Markdown',
          icon: 'eye',
          value: '',
          available: has('SettingsAPI'),
        },
      ],
    },
    {
      title: 'Dotnote AI',
      rows: [
        {
          id: 'integrations',
          label: 'AI provider',
          icon: 'sparkles',
          value: ai.activeProvider?.name ?? 'Not configured',
          available: has('AIAPI'),
        },
      ],
    },
    {
      title: 'Advanced',
      rows: [
        {
          id: 'sync',
          label: 'Data synchronization',
          icon: 'refresh-cw',
          value: sync.status.phase === 'off' ? 'Off' : sync.status.phase,
          available: has('CloudSyncAPI'),
        },
      ],
    },
  ]
    .map((group) => ({
      ...group,
      rows: group.rows.filter((row) => row.available),
    }))
    .filter((group) => group.rows.length),
)

onMounted(() => {
  if (has('AccountAPI')) void account.load().catch(() => undefined)
  if (has('AIAPI')) void ai.load()
  if (has('CloudSyncAPI')) void sync.refresh().catch(() => undefined)
})
</script>

<template>
  <nav class="mobile-preferences-list" aria-label="Preference sections">
    <section
      v-for="group in groups"
      :key="group.title"
      class="mobile-preferences-group"
    >
      <h3>{{ group.title }}</h3>
      <div class="mobile-preferences-card">
        <button
          v-for="row in group.rows"
          :key="row.label"
          type="button"
          @click="emit('select', row.id)"
        >
          <UiIcon :name="row.icon" /><span class="mobile-preferences-label">{{
            row.label
          }}</span>
          <span v-if="row.value" class="mobile-preferences-value">{{
            row.value
          }}</span><UiIcon name="chevron-right" />
        </button>
      </div>
    </section>
    <section v-if="has('AccountAPI')" class="mobile-preferences-group">
      <h3>Account</h3>
      <div class="mobile-preferences-card">
        <button
          v-if="account.session.signedIn"
          type="button"
          @click="emit('select', 'profile')"
        >
          <UiIcon name="circle-user-round" /><span
            class="mobile-preferences-label"
            >Email</span
          ><span class="mobile-preferences-value">{{
            account.session.user?.email
          }}</span
          ><UiIcon name="chevron-right" />
        </button>
        <button
          type="button"
          class="mobile-preferences-sign"
          @click="
            account.session.signedIn
              ? account.signOut()
              : emit('select', 'profile')
          "
        >
          {{ account.session.signedIn ? 'Sign out' : 'Sign in' }}
        </button>
      </div>
    </section>
  </nav>
</template>
