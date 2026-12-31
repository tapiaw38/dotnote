<script setup lang="ts">
import { useAgentReview } from '../../composables/useAgentReview'
import AgentFolderLinkDetails from './AgentFolderLinkDetails.vue'
import TextDiff from './TextDiff.vue'
import ModalForm from './ModalForm.vue'
import type { AgentReviewModalProps } from './AgentReviewModal.types'

const props = defineProps<AgentReviewModalProps>()
const {
  proposal,
  loading,
  status,
  applying,
  finished,
  diff,
  kindLabel,
  header,
  accessHint,
  back,
  close,
  reject,
  accept,
} = useAgentReview(props.proposalId)
</script>

<template>
  <ModalForm
    icon="agent"
    title="Review agent proposal"
    :form="false"
    @close="close"
  >
    <p v-if="loading" class="dialog-hint">Loading proposal…</p>
    <p v-else-if="!proposal" class="dialog-hint">{{ status }}</p>
    <template v-else>
      <p class="dialog-hint">{{ header }}</p>
      <p class="dialog-hint">{{ kindLabel }}</p>
      <AgentFolderLinkDetails
        v-if="proposal.link"
        :link="proposal.link"
        :notebook-id="proposal.notebookId"
      />
      <template v-else-if="proposal.kind === 'notebook'">
        <p>
          This notebook will be shared with connected agents. Other notebooks
          inside its parent will not be shared automatically.
        </p>
        <p v-if="proposal.linked" role="alert" class="dialog-hint">
          This notebook is inside a linked folder. Its notes will also be
          synchronized to that folder.
        </p>
      </template>
      <TextDiff v-else-if="diff" :sections="diff" />
      <p v-if="accessHint" id="agentAccessHint" class="dialog-hint">
        {{ accessHint }}
      </p>
      <div class="workspace-row">
        <div></div>
        <div class="workspace-actions">
          <button type="button" :disabled="applying" @click="back">Back</button>
          <button
            type="button"
            :disabled="applying || finished"
            @click="reject"
          >
            Reject
          </button>
          <button
            type="button"
            class="primary"
            :disabled="applying || finished || !!accessHint"
            :aria-describedby="accessHint ? 'agentAccessHint' : undefined"
            @click="accept"
          >
            {{
              proposal.kind === 'relink'
                ? 'Move folder link'
                : proposal.link
                  ? 'Link folder'
                  : proposal.kind === 'notebook'
                    ? 'Create notebook'
                    : 'Accept change'
            }}
          </button>
        </div>
      </div>
      <p class="dialog-hint" role="status">{{ status }}</p>
    </template>
  </ModalForm>
</template>
