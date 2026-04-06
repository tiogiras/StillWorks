<script setup lang="ts">
import { ref } from "vue";
import { Search, RefreshCw, ChevronRight } from "lucide-vue-next";

defineProps<{ 
  loading: boolean, 
  installations: any[] 
}>();

const emit = defineEmits(['scan', 'select']);
const scanPath = ref("");

const handleScan = () => {
  emit('scan', scanPath.value);
};
</script>

<template>
  <section class="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-700 rounded-2xl p-6 shadow-sm">
    <h2 class="text-xs font-bold uppercase tracking-widest text-zinc-400 mb-4">
      Lokale Versionen finden
    </h2>
    <div class="flex flex-col md:flex-row gap-3">
      <div class="relative flex-1">
        <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-zinc-400" />
        <input
          v-model="scanPath"
          placeholder="D:\Programs\Unity\Editor"
          class="w-full bg-zinc-50 dark:bg-zinc-950 border border-zinc-200 dark:border-zinc-700 rounded-xl pl-10 pr-4 py-3 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 dark:text-white"
        />
      </div>
      <button
        @click="handleScan"
        :disabled="loading"
        class="bg-zinc-900 dark:bg-blue-600 hover:bg-black dark:hover:bg-blue-700 text-white font-bold rounded-xl px-8 py-3 transition-all text-sm disabled:opacity-50 cursor-pointer"
      >
        <div class="flex items-center gap-2">
          <RefreshCw v-if="loading" class="w-4 h-4 animate-spin" />
          <span>{{ loading ? "Scanne..." : "Suchen" }}</span>
        </div>
      </button>
    </div>

    <div v-if="installations.length > 0" class="mt-8 space-y-3">
      <div
        v-for="inst in installations"
        :key="inst.path"
        class="flex items-center justify-between p-4 rounded-xl border border-zinc-100 dark:border-zinc-800 hover:bg-zinc-50 dark:hover:bg-zinc-800/40 transition-all"
      >
        <div class="flex flex-col overflow-hidden mr-4">
          <span class="font-bold text-zinc-800 dark:text-zinc-100">{{ inst.version }}</span>
          <span class="text-xs text-zinc-400 truncate">{{ inst.path }}</span>
        </div>
        <button
          @click="$emit('select', inst.path)"
          class="flex items-center gap-2 bg-blue-50 dark:bg-blue-900/20 text-blue-600 dark:text-blue-400 hover:bg-blue-600 hover:text-white px-4 py-2 rounded-lg text-xs font-bold transition-all cursor-pointer"
        >
          Benutzen <ChevronRight class="w-3 h-3" />
        </button>
      </div>
    </div>
  </section>
</template>
