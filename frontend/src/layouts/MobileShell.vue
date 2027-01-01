<script setup lang="ts">
import { reactive, watch } from 'vue'
import MobileDrawer from '../components/mobile/MobileDrawer.vue'
import MobileNoteList from '../components/mobile/MobileNoteList.vue'
import MobileNote from '../components/mobile/MobileNote.vue'
import ModalHost from '../components/modals/ModalHost.vue'
import NoticeToast from '../components/common/NoticeToast.vue'
import { useDrawerSwipe } from '../composables/useDrawerSwipe'
import { useLibrarySync } from '../composables/useLibrarySync'
import { useMobileNavigation } from '../composables/useMobileNavigation'
import { useNoteList } from '../composables/useNoteList'
import { useSystemBars } from '../composables/useSystemBars'

const list = reactive(useNoteList())
const navigation = reactive(useMobileNavigation())
const swipe = reactive(useDrawerSwipe())
useLibrarySync()
useSystemBars()

watch(
  () => list.noteId,
  (id) => list.trackNote(id),
  { immediate: true },
)
</script>

<template>
  <div
    class="m-shell"
    :class="{
      'note-open': navigation.noteOpen,
      'drawer-open': navigation.drawerOpen,
      'drawer-dragging': swipe.dragging,
    }"
    @touchstart.passive="swipe.onTouchStart"
    @touchmove="swipe.onTouchMove"
    @touchend="swipe.onTouchEnd"
    @touchcancel="swipe.onTouchEnd"
    @dragstart.capture.prevent
  >
    <MobileNoteList
      :class="{ 'm-behind': navigation.noteOpen }"
      :inert="navigation.drawerOpen"
      @menu="navigation.openDrawer"
      @open="navigation.openNote"
      @sync="navigation.syncNow(true)"
    />
    <MobileNote :inert="navigation.drawerOpen" @back="navigation.leaveNote" />
    <div
      class="m-scrim"
      :style="swipe.style"
      @click="navigation.closeDrawer"
    ></div>
    <MobileDrawer
      :style="swipe.style"
      :inert="!navigation.drawerOpen"
      @close="navigation.closeDrawer"
      @sync="navigation.syncNow(true)"
    />
    <NoticeToast />
    <ModalHost />
  </div>
</template>
