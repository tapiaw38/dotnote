<script setup lang="ts">
import { useAccount } from '../../composables/useAccount'

const account = useAccount()
</script>

<template>
  <p id="aiAccountNotice" class="dialog-hint">
    Sign in to Dotnote Cloud in Preferences, Profile, to use Dotnote AI and
    cloud storage. Notes on this computer stay available.
  </p>
  <button
    id="openAccountProfile"
    type="button"
    class="primary"
    @click="account.openProfile"
  >
    Open Profile
  </button>
</template>
