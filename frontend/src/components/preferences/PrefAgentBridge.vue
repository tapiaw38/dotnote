<script setup lang="ts">
import { reactive } from 'vue'
import {
  agentSetups,
  useAgentSettings,
} from '../../composables/useAgentSettings'
import { useEditorSettings } from '../../composables/useEditorSettings'
import type { AgentSetup } from '../../types/agent'
import DnDropdown from '../common/DnDropdown.vue'

const {
  agent,
  notebooks,
  books,
  form,
  setup,
  command,
  message,
  toggleBook,
  configure,
  copy,
  review,
} = useAgentSettings()
const editor = reactive(useEditorSettings())
</script>

<template>
  <section>
    <h3>Agent bridge (MCP)</h3>
    <p class="dialog-hint">
      Share specific notebooks with local agent clients. Access ends when you
      close Dotnote unless you choose to restore it on launch. Select child
      notebooks separately. A connected agent may send the notes it reads to its
      model provider.
    </p>
    <fieldset class="agent-scope">
      <legend>Allowed notebooks</legend>
      <div id="agentBooks">
        <label
          v-for="book in notebooks"
          :key="book.id"
          class="preference-check"
        >
          <input
            type="checkbox"
            :value="book.id"
            :checked="books.includes(book.id)"
            @change="
              toggleBook(book.id, ($event.target as HTMLInputElement).checked)
            "
          />
          {{ book.name }}
        </label>
        <p v-if="!notebooks.length" class="dialog-hint">
          Create a notebook before enabling agent access.
        </p>
      </div>
    </fieldset>
    <label class="preference-check">
      <input id="agentWrites" v-model="form.writes" type="checkbox" />
      Allow proposals for manual review
    </label>
    <label class="preference-check">
      <input id="agentDirectWrite" v-model="form.directWrite" type="checkbox" />
      <span
        >Direct write<small
          >Off by default. Only works while proposals are allowed. Lets
          connected agents create and update shared notes, move them between
          shared notebooks and move them to Trash without review. Changes are
          version-checked and marked unread. Linking a folder on disk always
          needs your approval.</small
        ></span
      >
    </label>
    <label class="preference-check">
      <input
        id="agentShareCustomTemplates"
        v-model="form.shareCustomTemplates"
        type="checkbox"
      />
      <span
        >Share custom templates<small
          >Off by default. Connected agents can read their contents and agent
          instructions. Choose Update access or Enable bridge to save this
          setting.</small
        ></span
      >
    </label>
    <label class="preference-check">
      <input id="agentRestore" v-model="form.restore" type="checkbox" />
      <span
        >Restore bridge on launch<small
          >Off by default. Choose Update access or Enable bridge to save this
          setting. Restores the same notebook access and proposal permission
          after restart, but not connections or pending proposals.</small
        ></span
      >
    </label>
    <label class="preference-check">
      <input
        id="agentHighlights"
        type="checkbox"
        :checked="!editor.settings.hideAgentChanges"
        @change="
          editor.updateSettings({
            hideAgentChanges: !($event.target as HTMLInputElement).checked,
          })
        "
      />
      <span
        >Highlight agent changes<small
          >On by default. Shows added lines in green and removed ones in red,
          with a button to reach the ones outside the view.</small
        ></span
      >
    </label>
    <label class="preference-check">
      <input
        id="agentSound"
        type="checkbox"
        :checked="agent.agent.connectionSound"
        @change="
          agent.setConnectionSound(($event.target as HTMLInputElement).checked)
        "
      />
      <span
        >Sound when an agent connects<small
          >On by default. The same client and project stays silent until it has
          been away for 10 minutes.</small
        ></span
      >
    </label>
    <div class="dialog-actions">
      <button
        id="playAgentSound"
        type="button"
        @click="agent.playConnectionSound()"
      >
        Play connection sound
      </button>
    </div>
    <label class="preference-check">
      <input
        id="proposalSound"
        type="checkbox"
        :checked="agent.agent.proposalSound"
        @change="
          agent.setProposalSound(($event.target as HTMLInputElement).checked)
        "
      />
      <span
        >Sound when a proposal is waiting<small
          >On by default. Proposals made within 10 seconds sound once. There are
          no reminders.</small
        ></span
      >
    </label>
    <div class="dialog-actions agent-sound-actions">
      <button
        id="playProposalSound"
        type="button"
        @click="agent.playProposalSound()"
      >
        Play proposal sound
      </button>
    </div>
    <div class="dialog-actions">
      <button
        v-if="agent.agent.enabled"
        id="disableAgent"
        type="button"
        :disabled="agent.busy"
        @click="configure(false)"
      >
        Disable
      </button>
      <button
        id="enableAgent"
        type="button"
        class="primary"
        :disabled="agent.busy || !notebooks.length"
        @click="configure(true)"
      >
        {{ agent.agent.enabled ? 'Update access' : 'Enable bridge' }}
      </button>
    </div>
    <div v-if="agent.agent.enabled" id="agentCommands">
      <label>Client setup</label>
      <DnDropdown
        variant="field"
        label="Client setup"
        :value="setup"
        :items="agentSetups"
        :display-label="
          agentSetups.find((item) => item.value === setup)?.label ?? ''
        "
        @change="setup = $event as AgentSetup"
      />
      <pre id="agentCommand" class="agent-command">{{ command }}</pre>
      <div class="dialog-actions">
        <button id="copyAgentCommand" type="button" @click="copy">
          Copy command
        </button>
        <button id="reviewFromSettings" type="button" @click="review">
          Review proposals
        </button>
      </div>
    </div>
    <p id="agentMessage" class="dialog-hint" role="status">{{ message }}</p>
  </section>
</template>
