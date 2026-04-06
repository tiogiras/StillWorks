<script setup lang="ts">
import { ref, onMounted, onUnmounted } from "vue";
import { useUnityScanner } from "./composables/useUnityScanner";
import { useReleases } from "./composables/useReleases";
import { useSettings } from "./composables/useSettings";

import Sidebar from "./components/Sidebar.vue";
import SettingsPanel from "./components/SettingsPanel.vue";
import ActiveRunner from "./components/ActiveRunner.vue";
import UnityScanner from "./components/UnityScanner.vue";
import ReleaseFeed from "./components/ReleaseFeed.vue";

const { 
  systemInfo, 
  foundInstallations, 
  loading, 
  fetchInfo, 
  startScan, 
  selectVersion 
} = useUnityScanner();

const { 
  unityReleases, 
  checkingReleases, 
  fetchReleases, 
  triggerCheck 
} = useReleases();

const { 
  discordWebhook, 
  saveStatus, 
  fetchDiscordSettings, 
  saveDiscord 
} = useSettings();

const isSettingsOpen = ref(false);
const isDarkMode = ref(false);

let ws: WebSocket | null = null;

const connectWebSocket = () => {
  const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  ws = new WebSocket(`${protocol}//${window.location.host}/ws`);
  ws.onmessage = (event) => {
    if (event.data === "new_release") fetchReleases();
  };
  ws.onclose = () => setTimeout(connectWebSocket, 3000);
};

const toggleDark = () => {
  isDarkMode.value = !isDarkMode.value;
  document.documentElement.classList.toggle("dark", isDarkMode.value);
};

onMounted(() => {
  fetchInfo();
  fetchReleases();
  fetchDiscordSettings();
  connectWebSocket();
});

onUnmounted(() => {
  if (ws) ws.close();
});
</script>

<template>
  <Sidebar
    :activePanel="isSettingsOpen ? 'settings' : null"
    @open-settings="isSettingsOpen = true"
  />
  
  <SettingsPanel
    :isOpen="isSettingsOpen"
    :isDarkMode="isDarkMode"
    v-model:discordWebhook="discordWebhook"
    :saveStatus="saveStatus"
    @close="isSettingsOpen = false"
    @save="saveDiscord"
    @toggle-dark="toggleDark"
  />

  <div class="min-h-screen p-4 md:p-8 max-w-6xl mx-auto font-sans pr-20">
    <header class="mb-12">
      <h1 class="text-2xl font-extrabold tracking-tight text-zinc-900 dark:text-white">Stillworks</h1>
      <p class="text-sm text-zinc-500 dark:text-zinc-400">Unity Test Automation Manager</p>
    </header>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
      <div class="lg:col-span-2 space-y-6">
        <ActiveRunner :unityPath="systemInfo.unity_path" />
        <UnityScanner 
          :loading="loading" 
          :installations="foundInstallations" 
          @scan="startScan"
          @select="selectVersion"
        />
      </div>

      <div class="lg:col-span-1">
        <ReleaseFeed 
          :releases="unityReleases" 
          :checking="checkingReleases" 
          @refresh="triggerCheck"
        />
      </div>
    </div>
  </div>
</template>
