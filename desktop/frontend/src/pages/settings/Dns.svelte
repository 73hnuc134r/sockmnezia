<script lang="ts">
  import { untrack } from "svelte";
  import { Core, type engine } from "../../lib/api";
  import { store } from "../../lib/store.svelte";
  import { t } from "../../lib/i18n";
  import Switch from "../../components/Switch.svelte";

  // Name lookups in TUN mode (D56): the servers for tunnelled lookups, the servers for names of sites the
  // rules send directly, and whether answers may contain IPv6 addresses. Empty lists mean the defaults.
  let { settings }: { settings: engine.Settings } = $props();

  const init = untrack(() => settings.options.vpn);
  let doh = $state((init.doh ?? []).join("\n"));
  let direct = $state((init.direct_doh ?? []).join("\n"));
  let defaults = $state<engine.DNSDefaults>({ doh: [], direct_doh: [] });
  Core.DNSDefaults().then((d) => (defaults = d));

  const lines = (s: string) => s.split(/[\s,]+/).map((x) => x.trim()).filter(Boolean);
  const same = (a: string[], b: string[] | null | undefined) => JSON.stringify(a) === JSON.stringify(b ?? []);

  async function save(patch: Partial<engine.VPNOptions>) {
    const vpn = { ...settings.options.vpn, ...patch };
    await store.act(() => Core.SetSettings({ ...settings, options: { ...settings.options, vpn } }), t("saved"));
  }
  function applyLists() {
    const d = lines(doh), dd = lines(direct);
    if (same(d, settings.options.vpn.doh) && same(dd, settings.options.vpn.direct_doh)) return;
    void save({ doh: d, direct_doh: dd });
  }
</script>

<div class="card">
  <h3>{t("d_dns_title")}</h3>
  <div class="hint">{t("d_dns_hint")}</div>
  <div class="field"><label for="d-doh">{t("d_dns_tunnel")}</label>
    <textarea id="d-doh" class="mono" rows="2" spellcheck="false" placeholder={(defaults.doh ?? []).join("\n")} bind:value={doh} onblur={applyLists}></textarea></div>
  <Switch label={t("d_dns_direct")} checked={!settings.options.vpn.direct_dns_off} hint={t("d_dns_direct_hint")}
    onchange={(on) => save({ direct_dns_off: !on })} />
  {#if !settings.options.vpn.direct_dns_off}
    <div class="field"><label for="d-direct">{t("d_dns_direct_servers")}</label>
      <textarea id="d-direct" class="mono" rows="2" spellcheck="false" placeholder={(defaults.direct_doh ?? []).join("\n")} bind:value={direct} onblur={applyLists}></textarea></div>
  {/if}
  <div class="hint">{t("d_dns_servers_hint")}</div>
  <Switch label={t("d_dns_ipv6")} checked={!!settings.options.vpn.ipv6} hint={t("d_dns_ipv6_hint")} onchange={(on) => save({ ipv6: on })} />
</div>

<style>
  textarea { width: 100%; resize: vertical; box-sizing: border-box; }
</style>
