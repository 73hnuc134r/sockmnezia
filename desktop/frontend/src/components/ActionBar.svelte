<script lang="ts">
  // The action bar at the bottom of every page (D43): the connection status (click checks the exit address and
  // country) with the mode chip at its end (how apps use the proxy: SOCKS5 / system proxy / TUN), the switcher
  // and start/stop.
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
  const modes = [
    { v: "", label: "d_mode_off", short: "d_mode_off_short", icon: "plug" },
    { v: "system", label: "d_mode_system", short: "d_mode_system_short", icon: "globe" },
    { v: "tun", label: "d_mode_tun", short: "d_mode_tun_short", icon: "shield" },
  ];
  const cur = $derived(modes.find((m) => m.v === mode) ?? modes[0]);
  let open = $state(false);

  function pick(v: string) {
    open = false;
    if (v !== mode) void store.setMode(v);
  }
  function outside(e: MouseEvent) {
    if (open && !(e.target as HTMLElement).closest(".modewrap")) open = false;
  }
</script>

<svelte:window onclick={outside} onkeydown={(e) => e.key === "Escape" && (open = false)} />
<div class="actionbar">
  <div class="status" class:on={st?.running && probe.state === "done"} class:bad={probe.state === "failed"}>
    <button class="check" disabled={!st?.running || probe.state === "testing"} onclick={() => store.checkExit()} title={t("d_click_to_check")}>
      <span class="led" class:lit={st?.running}></span>
      <span class="lines">
        {#if store.modeBusy}
          <span class="sl">{t(cur.label)}</span>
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
    <div class="modewrap">
      <button class="chip" disabled={store.modeBusy} onclick={() => (open = !open)} title={t("d_mode_choose")} aria-haspopup="menu" aria-expanded={open}>
        <Icon name={cur.icon} size={16} /><span>{t(cur.label)}</span><Icon name={open ? "down" : "up"} size={16} />
      </button>
      {#if open}
        <div class="modes" role="menu">
          {#each modes as m}
            <button role="menuitemradio" aria-checked={m.v === mode} class:on={m.v === mode} onclick={() => pick(m.v)}>
              <Icon name={m.icon} size={20} />
              <span class="mt"><b>{t(m.label)}</b><small>{t(m.short)}</small></span>
              {#if m.v === mode}<Icon name="check" size={18} />{/if}
            </button>
          {/each}
        </div>
      {/if}
    </div>
  </div>
  <button class="fab" onclick={() => (store.page = "servers")}><Icon name="swap" size={20} /><span class="lbl">{t("chain_switch")}</span></button>
  <button class="fab p" disabled={store.busy || store.modeBusy || (!st?.running && !!st?.chain_error)} onclick={() => store.startStop()}>
    <Icon name={st?.running ? "stop" : "play"} size={18} /><span class="lbl">{st?.running ? t("action_stop") : t("action_start")}</span>
  </button>
</div>

<style>
  .actionbar { display: flex; gap: 12px; align-items: center; }
  .status { flex: 1; height: 56px; border-radius: 16px; background: var(--s-high); color: var(--ink); display: flex; align-items: center; min-width: 0; padding-right: 10px; }
  .status.on { background: var(--primary-c); color: var(--on-primary-c); }
  .status.bad { background: var(--error-c); color: var(--on-error-c); }
  .check { flex: 1; height: 100%; border: 0; border-radius: 16px; background: transparent; color: inherit; display: flex; gap: 10px; align-items: center;
    padding: 0 12px 0 18px; cursor: pointer; min-width: 0; white-space: nowrap; overflow: hidden; text-align: left; }
  .check:hover:not(:disabled) { background: var(--state); }
  .check:disabled { cursor: default; }
  .lines { flex: 1; min-width: 0; display: grid; gap: 2px; }
  .sl { font-weight: 500; overflow: hidden; text-overflow: ellipsis; }
  .sub { display: flex; gap: 6px; align-items: center; opacity: 0.85; overflow: hidden; text-overflow: ellipsis; font-size: 13px; }
  .refresh { display: grid; place-items: center; flex: none; }
  .led { width: 10px; height: 10px; border-radius: 50%; border: 2px solid var(--outline); flex: none; }
  .led.lit { background: var(--primary); border-color: var(--primary); }
  /* The mode chip at the end of the status; its menu opens upward. */
  .modewrap { position: relative; flex: none; margin-left: 8px; }
  .chip { display: inline-flex; gap: 6px; align-items: center; height: 36px; padding: 0 10px 0 12px; border: 0; border-radius: 10px; cursor: pointer;
    background: color-mix(in srgb, currentColor 12%, transparent); color: inherit; font: 500 13.5px/18px var(--ui); white-space: nowrap; }
  .chip:hover:not(:disabled) { background: color-mix(in srgb, currentColor 18%, transparent); }
  .chip:disabled { opacity: 0.5; cursor: default; }
  .modes { position: absolute; bottom: calc(100% + 18px); right: -10px; z-index: 20; width: 340px; padding: 6px; display: grid; gap: 2px;
    background: var(--s-low); color: var(--ink); border-radius: 16px; box-shadow: var(--shadow-dlg); }
  .modes button { display: flex; gap: 12px; align-items: center; padding: 10px 12px; border: 0; border-radius: 12px; background: transparent; color: inherit; cursor: pointer; text-align: left; }
  .modes button:hover { background: var(--state); }
  .modes button.on { background: var(--secondary-c); color: var(--on-secondary-c); }
  .mt { flex: 1; display: grid; min-width: 0; }
  .mt b { font-weight: 500; }
  .mt small { font-size: 12.5px; line-height: 17px; opacity: 0.8; }
  /* Narrow windows: the switch and start buttons keep only their icons. */
  @media (max-width: 1080px) { .fab .lbl { display: none; } .fab { padding: 0; width: 56px; } }
</style>
