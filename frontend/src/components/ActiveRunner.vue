<script setup lang="ts">
import { CheckCircle2, AlertTriangle } from "lucide-vue-next";
defineProps<{ unityPath: string }>();
</script>

<template>
  <section class="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-700 rounded-2xl p-6 shadow-sm">
    <div class="flex items-center justify-between mb-4">
      <h2 class="text-xs font-bold uppercase tracking-widest text-zinc-400">
        Aktiver Runner
      </h2>
      <CheckCircle2 v-if="unityPath" class="w-4 h-4 text-emerald-500" />
    </div>
    <div v-if="unityPath" class="flex items-center gap-3">
      <code class="text-sm font-mono text-zinc-600 dark:text-zinc-300 break-all bg-zinc-50 dark:bg-zinc-800/50 p-4 rounded-xl border border-zinc-100 dark:border-zinc-800 flex-1">
        {{ unityPath }}
      </code>
    </div>
    <div v-else class="bg-amber-50 dark:bg-amber-900/10 border border-amber-100 dark:border-amber-900/30 p-4 rounded-xl flex items-center gap-3 text-amber-600 dark:text-amber-400 text-sm">
      <AlertTriangle class="w-5 h-5" />
      <span>Keine Unity-Version ausgewählt</span>
    </div>
  </section>
</template>
