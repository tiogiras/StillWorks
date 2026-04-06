import { ref } from "vue";

export function useUnityScanner() {
  const systemInfo = ref({ unity_path: "", os: "" });
  const foundInstallations = ref<any[]>([]);
  const loading = ref(false);

  const fetchInfo = async () => {
    const res = await fetch("/api/system-info");
    systemInfo.value = await res.json();
  };

  const startScan = async (path: string) => {
    loading.value = true;
    const res = await fetch(`/api/scan?path=${encodeURIComponent(path)}`);
    foundInstallations.value = await res.json();
    loading.value = false;
  };

  const selectVersion = async (path: string) => {
    await fetch("/api/set-active", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ path }),
    });
    await fetchInfo();
    foundInstallations.value = [];
  };

  return { systemInfo, foundInstallations, loading, fetchInfo, startScan, selectVersion };
}
