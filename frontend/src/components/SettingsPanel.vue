<script setup lang="ts">
import { X, Bell, Save, Moon, Sun } from 'lucide-vue-next'

defineProps<{ 
  isOpen: boolean, 
  discordWebhook: string, 
  saveStatus: string,
  isDarkMode: boolean 
}>()

const emit = defineEmits(['close', 'update:discordWebhook', 'save', 'toggle-dark'])
</script>

<template>
  <div 
    v-if="isOpen" 
    @click="$emit('close')" 
    class="fixed inset-0 bg-black/20 backdrop-blur-sm z-50"
  ></div>

  <div 
    class="fixed right-0 top-0 h-screen w-full max-w-md bg-white dark:bg-zinc-900 shadow-2xl z-50 transform transition-transform duration-300 ease-in-out border-l border-zinc-200 dark:border-zinc-800"
    :class="isOpen ? 'translate-x-0' : 'translate-x-full'"
  >
    <div class="p-6 h-full flex flex-col">
      <div class="flex justify-between items-center mb-8">
        <h2 class="text-xl font-bold dark:text-white">Einstellungen</h2>
        <button @click="$emit('close')" class="p-2 hover:bg-zinc-100 dark:hover:bg-zinc-800 rounded-lg transition-colors">
          <X class="w-5 h-5 text-zinc-500" />
        </button>
      </div>

      <div class="space-y-8">
        <div>
          <h3 class="text-xs font-bold uppercase tracking-widest text-zinc-400 mb-4">Erscheinungsbild</h3>
          <div class="flex items-center justify-between p-4 bg-zinc-50 dark:bg-zinc-800/50 rounded-2xl border border-zinc-100 dark:border-zinc-800">
            <div class="flex items-center gap-3">
              <Moon v-if="isDarkMode" class="w-5 h-5 text-blue-400" />
              <Sun v-else class="w-5 h-5 text-amber-500" />
              <span class="text-sm font-medium dark:text-zinc-200">Dark Mode</span>
            </div>
            
            <button 
              @click="$emit('toggle-dark')"
              class="relative inline-flex h-6 w-11 items-center rounded-full transition-colors focus:outline-none"
              :class="isDarkMode ? 'bg-blue-600' : 'bg-zinc-300 dark:bg-zinc-600'"
            >
              <span
                class="inline-block h-4 w-4 transform rounded-full bg-white transition-transform"
                :class="isDarkMode ? 'translate-x-6' : 'translate-x-1'"
              />
            </button>
          </div>
        </div>

        <div>
          <div class="flex items-center gap-2 mb-4 text-zinc-400">
            <Bell class="w-4 h-4" />
            <h3 class="text-xs font-bold uppercase tracking-widest">Discord Webhook</h3>
          </div>
          
          <div class="space-y-3">
            <input 
              :value="discordWebhook" 
              @input="e => $emit('update:discordWebhook', (e.target as HTMLInputElement).value)"
              type="password"
              placeholder="URL einfügen..."
              class="w-full bg-zinc-50 dark:bg-zinc-950 border border-zinc-200 dark:border-zinc-700 rounded-xl px-4 py-3 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 dark:text-white"
            />
            <button 
              @click="$emit('save')" 
              class="w-full bg-blue-600 hover:bg-blue-700 text-white font-bold rounded-xl px-6 py-3 transition-all text-sm flex items-center justify-center gap-2"
            >
              <Save class="w-4 h-4" />
              <span>Webhook speichern</span>
            </button>
            <p v-if="saveStatus" class="text-center text-xs text-blue-500 font-medium">{{ saveStatus }}</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
