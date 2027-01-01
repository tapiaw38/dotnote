<script setup lang="ts">
import { useAccount } from '../../composables/useAccount'
import { usePlatform } from '../../composables/usePlatform'

const account = useAccount()
const { isMobile } = usePlatform()
</script>

<template>
  <p id="aiAccountNotice" class="dialog-hint">
    Sign in to Dotnote Cloud in Preferences, Profile, to use Dotnote AI and
    cloud storage. Notes on
    {{ isMobile ? 'this device' : 'this computer' }} stay available.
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
