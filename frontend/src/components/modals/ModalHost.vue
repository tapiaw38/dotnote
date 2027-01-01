<script setup lang="ts">
import { useModalStore } from '../../stores/modalStore'
import { usePlatform } from '../../composables/usePlatform'
import MobileContextMenu from '../mobile/MobileContextMenu.vue'
import MobilePreferencesDialog from '../mobile/MobilePreferencesDialog.vue'
import MobileNotebookName from '../mobile/MobileNotebookName.vue'
import ActivityModal from './ActivityModal.vue'
import AgentProposalsModal from './AgentProposalsModal.vue'
import AgentReviewModal from './AgentReviewModal.vue'
import AiEditModal from './AiEditModal.vue'
import BacklinksModal from './BacklinksModal.vue'
import ConfirmModal from './ConfirmModal.vue'
import EditTemplateModal from './EditTemplateModal.vue'
import LinkPickerModal from './LinkPickerModal.vue'
import GuideModal from './GuideModal.vue'
import LibraryModal from './LibraryModal.vue'
import MoveTargetModal from './MoveTargetModal.vue'
import NotebookContextModal from './NotebookContextModal.vue'
import NotebookIconModal from './NotebookIconModal.vue'
import NotebookNameModal from './NotebookNameModal.vue'
import NoteContextModal from './NoteContextModal.vue'
import PathModal from './PathModal.vue'
import PreferencesDialog from './PreferencesDialog.vue'
import OutlineModal from './OutlineModal.vue'
import CommandPalette from './CommandPalette.vue'
import RevisionsModal from './RevisionsModal.vue'
import SaveTemplateModal from './SaveTemplateModal.vue'
import TemplatePickerModal from './TemplatePickerModal.vue'

const modal = useModalStore()
const { isMobile } = usePlatform()
</script>

<template>
  <CommandPalette v-if="modal.quickOpen" />
  <template v-if="modal.current" :key="modal.serial">
    <TemplatePickerModal v-if="modal.current.kind === 'templatePicker'" />
    <SaveTemplateModal
      v-else-if="modal.current.kind === 'saveTemplate'"
      :note-id="modal.current.noteId"
    />
    <EditTemplateModal
      v-else-if="modal.current.kind === 'editTemplate'"
      :template-id="modal.current.templateId"
    />
    <ConfirmModal
      v-else-if="modal.current.kind === 'deleteNote'"
      kind="deleteNote"
      :target-id="modal.current.noteId"
    />
    <ConfirmModal
      v-else-if="modal.current.kind === 'publishNote'"
      kind="publishNote"
      :target-id="modal.current.noteId"
    />
    <ConfirmModal
      v-else-if="modal.current.kind === 'updatePublished'"
      kind="updatePublished"
      :target-id="modal.current.noteId"
    />
    <ConfirmModal
      v-else-if="modal.current.kind === 'unpublishNote'"
      kind="unpublishNote"
      :target-id="modal.current.noteId"
    />
    <ConfirmModal
      v-else-if="modal.current.kind === 'removeTemplate'"
      kind="removeTemplate"
      :target-id="modal.current.templateId"
    />
    <BacklinksModal
      v-else-if="modal.current.kind === 'backlinks'"
      :note-id="modal.current.noteId"
    />
    <OutlineModal
      v-else-if="modal.current.kind === 'outline'"
      :note-id="modal.current.noteId"
    />
    <LinkPickerModal
      v-else-if="modal.current.kind === 'linkPicker'"
      :note-id="modal.current.noteId"
    />
    <RevisionsModal
      v-else-if="modal.current.kind === 'revisions'"
      :note-id="modal.current.noteId"
    />
    <RevisionsModal
      v-else-if="modal.current.kind === 'revisionPreview'"
      :note-id="modal.current.noteId"
      :index="modal.current.index"
    />
    <MobileNotebookName
      v-else-if="modal.current.kind === 'notebookName' && isMobile"
      :parent-id="modal.current.parentId"
      :rename-id="modal.current.renameId"
    />
    <NotebookNameModal
      v-else-if="modal.current.kind === 'notebookName'"
      :parent-id="modal.current.parentId"
      :rename-id="modal.current.renameId"
    />
    <MobileContextMenu
      v-else-if="modal.current.kind === 'notebookContext' && isMobile"
      kind="notebook"
      :id="modal.current.notebookId"
    />
    <MobileContextMenu
      v-else-if="modal.current.kind === 'noteContext' && isMobile"
      kind="note"
      :id="modal.current.noteId"
    />
    <NotebookContextModal
      v-else-if="modal.current.kind === 'notebookContext'"
      :notebook-id="modal.current.notebookId"
    />
    <NotebookIconModal
      v-else-if="modal.current.kind === 'notebookIcon'"
      :notebook-id="modal.current.notebookId"
    />
    <NoteContextModal
      v-else-if="modal.current.kind === 'noteContext'"
      :note-id="modal.current.noteId"
    />
    <MoveTargetModal
      v-else-if="modal.current.kind === 'moveTarget'"
      :target="modal.current.target"
      :id="modal.current.id"
    />
    <ConfirmModal
      v-else-if="modal.current.kind === 'deleteNotebook'"
      kind="deleteNotebook"
      :target-id="modal.current.notebookId"
    />
    <GuideModal v-else-if="modal.current.kind === 'guide'" />
    <AgentProposalsModal v-else-if="modal.current.kind === 'agentProposals'" />
    <AgentReviewModal
      v-else-if="modal.current.kind === 'agentReview'"
      :proposal-id="modal.current.proposalId"
    />
    <ActivityModal v-else-if="modal.current.kind === 'activity'" />
    <AiEditModal v-else-if="modal.current.kind === 'ai'" />
    <LibraryModal v-else-if="modal.current.kind === 'library'" />
    <MobilePreferencesDialog
      v-else-if="modal.current.kind === 'preferences' && isMobile"
      :tab="modal.current.tab"
    />
    <PreferencesDialog
      v-else-if="modal.current.kind === 'preferences'"
      :tab="modal.current.tab"
    />
    <PathModal
      v-else-if="modal.current.kind === 'path'"
      :purpose="modal.current.purpose"
      :notebook-id="modal.current.notebookId"
      :note-id="modal.current.noteId"
    />
  </template>
</template>
