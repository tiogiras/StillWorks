<script setup lang="ts">
import { Settings } from 'lucide-vue-next'
defineProps<{ activePanel?: string | null }>()
defineEmits(['open-settings'])
</script>

<template>
  <aside class="fixed right-0 top-0 h-screen z-40 flex flex-col items-end group">
    <div class="h-full bg-white dark:bg-zinc-900 border-l border-zinc-200 dark:border-zinc-800 w-16 group-hover:w-48 transition-all duration-300 ease-in-out shadow-xl flex flex-col pt-20">
      
      <button 
        @click="$emit('open-settings')"
        class="w-full flex items-center px-5 py-4 transition-colors overflow-hidden whitespace-nowrap"
        :class="activePanel === 'settings' ? 'text-blue-500 bg-blue-50/50 dark:bg-blue-900/20' : 'text-zinc-500 hover:text-blue-500 hover:bg-zinc-50 dark:hover:bg-zinc-800'"
      >
        <Settings class="w-6 h-6 min-w-[24px]" />
        <span class="ml-4 font-medium opacity-0 group-hover:opacity-100 transition-opacity duration-300">
          Einstellungen
        </span>
      </button>

    </div>
  </aside>
</template>
