<script setup lang="ts">
import { computed } from 'vue'
import UiIcon from '../common/UiIcon.vue'
import type {
  GetStartedCardEmits,
  GetStartedCardProps,
} from './GetStartedCard.types'

const props = defineProps<GetStartedCardProps>()
const emit = defineEmits<GetStartedCardEmits>()

const percent = computed(() =>
  Math.round((100 * props.completed.length) / props.goals.length),
)
const pending = computed(() =>
  props.goals.filter((goal) => !props.completed.includes(goal.id)).slice(0, 3),
)
</script>

<template>
  <section id="getStarted" class="get-started" aria-label="Get started">
    <div class="get-started-head">
      <button id="openGuide" type="button" @click="emit('open')">
        <UiIcon name="guide-rocket" />
        <span class="nav-label">Get started</span>
      </button>
      <div class="guide-progress-display">
        <span
          id="guideRing"
          aria-hidden="true"
          :style="{ '--guide-progress': `${percent}%` }"
        ></span>
        <span
          id="guideProgress"
          role="progressbar"
          aria-valuemin="0"
          aria-valuemax="100"
          :aria-valuenow="percent"
          :aria-label="`${completed.length} of ${goals.length} goals complete`"
          >{{ percent }}%</span
        >
      </div>
      <button
        id="hideGuide"
        type="button"
        title="Hide Get started"
        aria-label="Hide Get started"
        @click="emit('hide')"
      >
        <UiIcon name="x" />
      </button>
    </div>
    <div v-if="pending.length" id="guideTasks">
      <button
        v-for="goal in pending"
        :key="goal.id"
        type="button"
        class="guide-task"
        :title="goal.title"
        @click="emit('goal', goal.id)"
      >
        <UiIcon name="circle" />
        <span class="nav-label">{{ goal.title }}</span>
      </button>
    </div>
  </section>
</template>
