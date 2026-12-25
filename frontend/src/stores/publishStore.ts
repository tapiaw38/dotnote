import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { PublishService } from '../services/publish/publishService'

export const usePublishStore = (service: PublishService) =>
  defineStore('publish', () => {
    const configured = ref(false)

    async function load() {
      configured.value = (await service.state()).configured
    }

    async function connect(token: string) {
      configured.value = (await service.connect(token)).configured
    }

    async function disconnect() {
      configured.value = (await service.disconnect()).configured
    }

    return {
      configured,
      load,
      connect,
      disconnect,
      publish: (noteId: string, html: string) => service.publish(noteId, html),
      unpublish: (noteId: string) => service.unpublish(noteId),
    }
  })
