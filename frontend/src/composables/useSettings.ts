import { ref } from "vue";

export function useSettings() {
  const discordWebhook = ref("");
  const saveStatus = ref("");

  const fetchDiscordSettings = async () => {
    const res = await fetch("/api/settings/discord/get");
    const data = await res.json();
    discordWebhook.value = data.url;
  };

  const saveDiscord = async () => {
    saveStatus.value = "Speichere...";
    const res = await fetch("/api/settings/discord", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ url: discordWebhook.value }),
    });
    if (res.ok) {
      saveStatus.value = "Gespeichert!";
      setTimeout(() => { saveStatus.value = ""; }, 2000);
    }
  };

  return { discordWebhook, saveStatus, fetchDiscordSettings, saveDiscord };
}
