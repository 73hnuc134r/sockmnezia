<script lang="ts">
  import { onDestroy } from "svelte";
  import { Desktop, type engine } from "../lib/api";
  import { store } from "../lib/store.svelte";
  import { t } from "../lib/i18n";
  import { bytes } from "../lib/format";
  import Icon from "./Icon.svelte";

  // In-app update (D48): download, verify against SHA256SUMS, install, restart. Where this copy can't update
  // itself (e.g. a package without pkexec) only the release page is offered.
  let { small = false }: { small?: boolean } = $props();
  let method = $state<string | null>(null);
  Desktop.UpdateMethod().then((m) => (method = m));
  let running = $state(false);
  let prog = $state<engine.DownloadProgress | null>(null);
  let timer: ReturnType<typeof setInterval> | undefined;
  onDestroy(() => clearInterval(timer));

  async function install() {
    running = true;
    timer = setInterval(async () => (prog = await Desktop.UpdateProgress()), 400);
    const ok = await store.act(() => Desktop.InstallUpdate().then(() => true));
    clearInterval(timer);
    prog = null;
    if (ok) store.toast(t("d_update_restarting"));
    else running = false;
  }
  const label = $derived(
    !running ? t("d_update_now")
    : prog?.verifying ? t("d_update_verifying")
    : prog && prog.total ? t("d_update_downloading", `${bytes(prog.done)} / ${bytes(prog.total)}`)
    : t("d_update_installing"),
  );
</script>

{#if method}
  <button class="btn p" class:small disabled={running} onclick={install}><Icon name="import" size={16} />{label}</button>
{/if}
<button class="btn flat" class:small onclick={() => Desktop.OpenURL(store.update!.url)}>{t("open_release")}</button>
