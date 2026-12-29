<script setup lang="ts">
import { useAgentPanel } from '../../composables/useAgentPanel'
import { agentAgo, agentClientColor } from '../../utils/agentClients'
import UiIcon from '../common/UiIcon.vue'

const {
  agent,
  startResize,
  moveResize,
  endResize,
  keyResize,
  openNote,
  review,
} = useAgentPanel()
</script>

<template>
  <section
    v-if="agent.visible"
    id="agentActivity"
    class="agent-activity"
    :class="{ expanded: agent.expanded }"
    aria-label="Agent activity"
  >
    <div
      v-show="agent.expanded"
      id="agentResize"
      data-agent-control="resize"
      class="agent-resize"
      role="separator"
      aria-orientation="horizontal"
      aria-label="Agent activity height"
      :aria-valuenow="agent.panel.height"
      :tabindex="agent.expanded ? 0 : -1"
      @pointerdown="startResize"
      @pointermove="moveResize"
      @pointerup="endResize"
      @pointercancel="endResize"
      @keydown="keyResize"
    ></div>
    <button
      id="agentToggle"
      data-agent-control="toggle"
      class="agent-head"
      type="button"
      :aria-expanded="agent.expanded"
      aria-controls="agentSessions"
      @click="agent.toggle()"
    >
      <span id="agentSummary">{{ agent.summary }}</span>
      <span id="agentHeadIcons" class="agent-head-icons" aria-hidden="true">
        <UiIcon
          v-for="client in agent.agent.clients.slice(0, 4)"
          :key="client.id"
          name="agent"
          class="agent-client-icon"
          :style="{ color: agentClientColor(client.name) }"
        />
      </span>
      <span class="sidebar-chevron" aria-hidden="true"></span>
    </button>
    <div v-if="agent.agent.pending.length" id="agentQueue" class="agent-queue">
      <button
        id="agentReview"
        data-agent-control="review"
        type="button"
        @click="review"
      >
        <UiIcon name="file-text" />
        <span id="agentReviewLabel" aria-live="polite">{{
          agent.reviewLabel
        }}</span>
      </button>
    </div>
    <Transition name="agent-history">
      <div
        v-show="agent.expanded"
        id="agentSessions"
        class="agent-sessions"
        :inert="!agent.expanded"
        :style="{ '--agent-history-height': `${agent.panel.height}px` }"
      >
        <div
          v-for="session in agent.sessions"
          :key="session.id"
          class="agent-session"
        >
          <div class="agent-session-title" :title="session.title">
            <UiIcon
              name="agent"
              class="agent-client-icon"
              :style="{ color: agentClientColor(session.clientName) }"
            />
            <span>{{ session.title }}</span>
          </div>
          <button
            v-for="row in session.rows"
            :key="row.key"
            type="button"
            class="agent-event"
            :data-agent-control="row.key"
            :class="`agent-${row.type}`"
            :title="`${row.label}: ${row.title}`"
            @click="openNote(row.noteId)"
          >
            <UiIcon :name="row.icon" />
            <span class="agent-event-title">{{ row.title }}</span>
            <time
              class="agent-event-time"
              :datetime="new Date(row.at).toISOString()"
              >{{ agentAgo(row.at, agent.now) }}</time
            >
          </button>
          <p v-if="!session.rows.length" class="agent-empty">No activity yet</p>
        </div>
      </div>
    </Transition>
  </section>
</template>
