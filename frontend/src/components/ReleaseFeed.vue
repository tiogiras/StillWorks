<script setup lang="ts">
import { RefreshCw, ExternalLink } from "lucide-vue-next";

defineProps<{ 
  releases: any[], 
  checking: boolean 
}>();

defineEmits(['refresh']);

const formatDate = (dateStr: string) => {
  if (!dateStr) return "";
  try {
    const date = new Date(dateStr);
    return date.toLocaleDateString("de-DE", {
      day: "2-digit",
      month: "short",
      year: "numeric",
    });
  } catch (e) {
    return dateStr;
  }
};
</script>

<template>
  <section class="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-700 rounded-2xl p-6 shadow-sm sticky top-8">
    <div class="flex justify-between items-center mb-8">
      <h2 class="text-xs font-bold uppercase tracking-widest text-zinc-400">
        Release Feed
      </h2>
      <button
        @click="$emit('refresh')"
        class="p-2 text-zinc-400 hover:text-blue-500 transition-colors cursor-pointer"
      >
        <RefreshCw
          class="w-4 h-4"
          :class="{ 'animate-spin': checking }"
        />
      </button>
    </div>
    <div class="space-y-6">
      <div
        v-for="rel in releases"
        :key="rel.ID"
        class="relative pl-6 border-l-2 border-zinc-200 dark:border-zinc-800 hover:border-blue-500 transition-colors"
      >
        <div class="flex flex-col">
          <div class="flex items-center justify-between gap-2 mb-1">
            <span class="text-sm font-bold dark:text-zinc-100">{{ rel.Version }}</span>
            <span class="text-[10px] text-zinc-400 font-medium">{{ formatDate(rel.ReleaseDate) }}</span>
          </div>
          <div class="flex items-center gap-3">
            <span
              v-if="rel.IsLTS"
              class="text-[9px] bg-emerald-100 dark:bg-emerald-900/30 text-emerald-600 dark:text-emerald-400 px-1.5 py-0.5 rounded font-black tracking-tighter uppercase"
            >
              LTS
            </span>
            <a
              :href="rel.Url"
              target="_blank"
              class="flex items-center gap-1 text-[10px] text-zinc-400 hover:text-blue-500 font-medium transition-colors"
            >
              Notes <ExternalLink class="w-2.5 h-2.5" />
            </a>
          </div>
        </div>
      </div>
      <div v-if="releases.length === 0" class="text-center py-12">
        <RefreshCw class="w-8 h-8 text-zinc-200 dark:text-zinc-800 mx-auto mb-3 animate-pulse" />
        <p class="text-xs text-zinc-400 italic">Warte auf Daten...</p>
      </div>
    </div>
  </section>
</template>
