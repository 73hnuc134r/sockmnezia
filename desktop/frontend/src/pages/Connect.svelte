<script lang="ts">
  import { Desktop } from "../lib/api";
  import { store } from "../lib/store.svelte";
  import { t, tp } from "../lib/i18n";
  import { bytes, countryName, duration, rate, strategyKey } from "../lib/format";
  import { errorText } from "../lib/errors";
  import Icon from "../components/Icon.svelte";
  import ServerTags from "../components/ServerTags.svelte";
  import UpdateButton from "../components/UpdateButton.svelte";
  import Tag from "../components/Tag.svelte";
  import Spark from "../components/Spark.svelte";

  const st = $derived(store.status);

  const probe = $derived(store.probe);


  const title = $derived(st?.server_id ? (store.servers.find((s) => s.id === st.server_id)?.name ?? "") : (st?.chain_name ?? ""));
  const lastDown = $derived(store.downRate.at(-1) ?? 0);
  const lastUp = $derived(store.upRate.at(-1) ?? 0);

  const sys = $derived(store.desktop?.sys_proxy);
  const mode = $derived(st?.mode === "vpn" ? "tun" : (st?.system_proxy ?? ""));
  let dnsWarning = $state(false);
  Desktop.TUNDNSWarning().then((w) => (dnsWarning = w));
  // Uptime, refreshed with the status (every second).
  const uptime = $derived(st?.running && st.started_at ? duration(Date.now() - new Date(st.started_at).getTime()) : "");
</script>

<div class="page">
  {#if store.update}
    <div class="banner row nowrap">
      <span class="grow">{t("update_available", store.update.version)}</span>
      <UpdateButton small />
      <button class="btn small flat" onclick={() => (store.update = null)}>{t("d_close")}</button>
    </div>
  {/if}
  <h1>{t("d_nav_connect")}</h1>

  <div class="grid">
   <div class="left">
    <section class="island chain">
      <div class="row nowrap">
        <span class="cap grow">{st?.group_id ? t("active_group") : st?.server_id ? t("d_active_server") : t("d_active_chain")}</span>
        {#if st?.chain_id && !st.server_id}
          <button class="btn" onclick={() => (store.page = "servers")}><Icon name="edit" size={18} />{t("chain_edit")}</button>
        {/if}
      </div>
      {#if st?.hops?.length}
        <h2 class="ellipsis">{title}</h2>
        <div class="hops">
          {#each st.hops as h, i}
            {#if i > 0}<div class="rail"></div>{/if}
            <div class="hop">
              <span class="num" class:amz={h.kind === "amnezia"}>{i + 1}</span>
              <span class="grow hinfo">
                <span class="ellipsis" class:warnc={h.missing}>{h.missing ? t("hop_missing") : h.name}</span>
                {#if h.kind === "group"}
                  <span class="tags"><Tag text={t("d_group_size", h.members?.length ?? 0)} tone="blue" /><Tag text={t(strategyKey(h.strategy))} /></span>
                  {#if h.running}
                    <!-- The running group: the server new connections use ("Fastest") and how many answer (D50). -->
                    {#if !h.live}<span class="small warnc">{t("group_none_live")}</span>
                    {:else}<span class="small inuse ellipsis">{#if h.in_use}<Icon name="check" size={14} /><b>{t("group_in_use", h.in_use)}</b>{#if h.in_use_ms}<span class="dim">· {t("conn_ping", h.in_use_ms)}</span>{/if}<span class="dim">·</span>{/if}<span class="dim">{t("group_live", h.live, h.members?.length ?? 0)}</span></span>{/if}
                  {:else}
                    <span class="dim small ellipsis">{(h.members ?? []).map((m) => m.name).join(" · ")}</span>
                  {/if}
                {:else if h.kind === "amnezia"}
                  <span class="tags"><Tag text="Amnezia" tone="blue" /></span>
                {:else if !h.missing}
                  <ServerTags protocol={h.protocol} security={h.security} network={h.network} port={h.port ?? 0} />
                {/if}
              </span>
              {#if h.country}<span class="ccpill"><span class="cc">{h.country.toUpperCase()}</span>{countryName(h.country)}</span>{/if}
            </div>
          {/each}
        </div>
      {:else}
        <div class="hint">{t("chain_none")}</div>
      {/if}
      {#if st?.chain_error}<div class="hint warn">{errorText(st.chain_error)}</div>{/if}
      <!-- What the retired "How apps use it" box warned about (the modes are described in the mode menu). -->
      {#if store.modeBusy}<div class="hint">{t("d_mode_waiting")}</div>{/if}
      {#if mode === "tun" && dnsWarning}<div class="hint warn">{t("d_tun_dns_warning")}</div>{/if}
      {#if mode === "tun" && st && !st.running}<div class="hint warn">{t("d_tun_blocking")}</div>{/if}
      {#if mode === "system" && st && sys && !sys.supported}<div class="hint warn selectable">{t("d_mode_unsupported", st.system_proxy_port)}</div>
      {:else if mode === "system" && sys?.error}<div class="hint warn">{t("d_mode_failed", sys.error)}</div>{/if}
      {#if st && st.auth_failures > 0}<div class="hint warn">{tp("auth_failures", st.auth_failures)}</div>{/if}
      {#if probe.state === "done" && probe.exit_is_entry}<div class="hint warn">{t("exit_is_entry", probe.ip)}</div>{/if}
      <span class="grow"></span>
      <div class="tiles">
        <div class="tile"><span class="tl">↓ {t("d_download")}</span><b>{st?.running ? rate(lastDown) : "—"}</b><Spark values={store.downRate} color="var(--primary)" /></div>
        <div class="tile"><span class="tl">↑ {t("d_upload")}</span><b>{st?.running ? rate(lastUp) : "—"}</b><Spark values={store.upRate} color="var(--tertiary)" /></div>
        <div class="tile"><span class="tl">{t("d_session")}</span><b>{st?.running ? bytes(st.up + st.down) : "—"}</b><span class="tl">{uptime ? t("d_running_for", uptime) : ""}</span></div>
      </div>
    </section>
   </div>
  </div>

</div>

<style>
  .page { display: flex; flex-direction: column; gap: 20px; min-height: 100%; }
  .banner { background: var(--secondary-c); color: var(--on-secondary-c); border-radius: 16px; padding: 8px 8px 8px 16px; }
  .grid { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; flex: 1; align-items: start; }
  .left { display: flex; flex-direction: column; align-self: stretch; }
  .left > .chain { flex: 1; }
  .hops { display: grid; }
  .inuse { display: flex; gap: 5px; align-items: center; color: var(--primary); }
  .inuse b { font-weight: 600; }
  .hop { display: flex; gap: 14px; align-items: center; padding: 6px 0; min-width: 0; }
  .rail { width: 2px; height: 10px; background: var(--outline-v); margin-left: 19px; }
  .num { width: 40px; height: 40px; flex: none; border-radius: 20px; background: var(--secondary-c); color: var(--on-secondary-c); display: grid; place-items: center; font-weight: 600; }
  .num.amz { background: var(--tertiary-c); color: var(--on-tertiary-c); }
  .hinfo { display: grid; gap: 4px; min-width: 0; font-size: 16px; }
  .tags { display: inline-flex; gap: 4px; }
  .ccpill { display: inline-flex; gap: 5px; align-items: center; font: 500 12px/16px var(--ui); background: var(--s-high); color: var(--muted); border-radius: 8px; padding: 3px 8px 3px 4px; white-space: nowrap; }
  .tiles { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; }
  .tile { background: var(--s); border-radius: 16px; padding: 10px 14px; display: grid; gap: 2px; min-width: 0; }
  .tile b { font-size: 18px; font-weight: 500; font-variant-numeric: tabular-nums; }
  .tl { font-size: 12px; color: var(--muted); }
</style>
