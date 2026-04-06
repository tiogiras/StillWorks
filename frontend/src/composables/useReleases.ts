import { ref } from "vue";

export function useReleases() {
  const unityReleases = ref<any[]>([]);
  const checkingReleases = ref(false);

  const fetchReleases = async () => {
    const res = await fetch("/api/releases");
    unityReleases.value = await res.json();
  };

  const triggerCheck = async () => {
    checkingReleases.value = true;
    await fetch("/api/check-now");
    setTimeout(() => { checkingReleases.value = false; }, 1000);
  };

  return { unityReleases, checkingReleases, fetchReleases, triggerCheck };
}
