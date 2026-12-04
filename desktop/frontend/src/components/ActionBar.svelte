<script lang="ts">
  // The action bar at the bottom of every page (D43): the connection status (click checks the exit address and
  // country), how apps use the proxy (SOCKS5 / system proxy / TUN), the switcher and start/stop.
  import { store } from "../lib/store.svelte";
  import { t } from "../lib/i18n";
  import { countryName, duration } from "../lib/format";
  import Icon from "./Icon.svelte";

  const st = $derived(store.status);
  const probe = $derived(store.probe);
  $effect(() => {
    const k = store.probeKey();
    if (store.probe.key !== k) store.probe = { state: "idle", key: k };
  });
  const uptime = $derived(st?.running && st.started_at ? duration(Date.now() - new Date(st.started_at).getTime()) : "");
  const mode = $derived(st?.mode === "vpn" ? "tun" : (st?.system_proxy ?? ""));
  const modes = [["", "d_mode_off"], ["system", "d_mode_system"], ["tun", "d_mode_tun"]];
</script>

<div class="actionbar">
  <button class="status" class:on={st?.running && probe.state === "done"} class:bad={probe.state === "failed"}
    disabled={!st?.running || probe.state === "testing"} onclick={() => store.checkExit()} title={t("d_click_to_check")}>
    <span class="led" class:lit={st?.running}></span>
    <span class="lines">
      {#if store.modeBusy}
        <span class="sl">{t("d_mode_tun")}</span>
        <span class="sub">{t("d_mode_waiting")}</span>
      {:else if !st?.running}
        <span class="sl">{t("d_not_running")}</span>
        <span class="sub">{t("d_start_hint")}</span>
      {:else if probe.state === "done"}
        <span class="sl">{t("conn_connected")} · {t("conn_ping", probe.ms)}{#if uptime} · {uptime}{/if}</span>
        <span class="sub">{#if probe.country}<span class="cc">{probe.country.toUpperCase()}</span>{countryName(probe.country)} ·{/if} <span class="selectable">{probe.ip}</span></span>
      {:else if probe.state === "testing"}
        <span class="sl">{t("d_running")}</span><span class="sub">{t("conn_testing")}</span>
      {:else if probe.state === "failed"}
        <span class="sl">{t("conn_failed")}</span><span class="sub">{t("d_click_to_check")}</span>
      {:else}
        <span class="sl">{t("d_running")}{#if uptime} · {uptime}{/if}</span><span class="sub">{t("d_click_to_check")}</span>
      {/if}
    </span>
    {#if st?.running}<span class="refresh"><Icon name="refresh" size={18} /></span>{/if}
  </button>
  <div class="modes" role="radiogroup" aria-label={t("d_how_apps")} title={t("d_how_apps")}>
    {#each modes as [v, label]}
      <button role="radio" aria-checked={mode === v} class:on={mode === v} disabled={store.modeBusy}
        onclick={() => mode !== v && store.setMode(v)}>{t(label)}</button>
    {/each}
  </div>
  <button class="fab" onclick={() => (store.page = "servers")}><Icon name="swap" size={20} /><span class="lbl">{t("chain_switch")}</span></button>
  <button class="fab p" disabled={store.busy || store.modeBusy || (!st?.running && !!st?.chain_error)} onclick={() => store.startStop()}>
    <Icon name={st?.running ? "stop" : "play"} size={18} /><span class="lbl">{st?.running ? t("action_stop") : t("action_start")}</span>
  </button>
</div>

<style>
  .actionbar { display: flex; gap: 12px; align-items: center; }
  .status { flex: 1; height: 56px; border: 0; border-radius: 16px; background: var(--s-high); color: var(--ink); display: flex; gap: 10px; align-items: center; padding: 0 18px;
    cursor: pointer; min-width: 0; white-space: nowrap; overflow: hidden; }
  .status:hover:not(:disabled) { box-shadow: inset 0 0 0 100px var(--state); }
  .status:disabled { cursor: default; }
  .status.on { background: var(--primary-c); color: var(--on-primary-c); }
  .status.bad { background: var(--error-c); color: var(--on-error-c); }
  .lines { flex: 1; min-width: 0; display: grid; gap: 2px; text-align: left; }
  .sl { font-weight: 500; overflow: hidden; text-overflow: ellipsis; }
  .sub { display: flex; gap: 6px; align-items: center; opacity: 0.85; overflow: hidden; text-overflow: ellipsis; font-size: 13px; }
  .refresh { display: grid; place-items: center; flex: none; }
  .led { width: 10px; height: 10px; border-radius: 50%; border: 2px solid var(--outline); flex: none; }
  .led.lit { background: var(--primary); border-color: var(--primary); }
  /* Mode: a segmented control as tall as the buttons beside it. */
  .modes { display: flex; height: 56px; padding: 4px; gap: 2px; border-radius: 16px; background: var(--s-high); flex: none; }
  .modes button { border: 0; border-radius: 12px; padding: 0 14px; background: transparent; color: var(--muted); font: 500 14px/18px var(--ui); cursor: pointer; white-space: nowrap; }
  .modes button:hover:not(:disabled):not(.on) { background: var(--state); color: var(--ink); }
  .modes button.on { background: var(--secondary-c); color: var(--on-secondary-c); }
  .modes button:disabled { opacity: 0.5; cursor: default; }
  /* Narrow windows: the switch and start buttons keep only their icons. */
  @media (max-width: 1080px) { .fab .lbl { display: none; } .fab { padding: 0; width: 56px; } }
</style>
