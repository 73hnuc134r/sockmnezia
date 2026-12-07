<script lang="ts">
  import { untrack } from "svelte";
  import { Clipboard } from "@wailsio/runtime";
  import { Core, Desktop, type engine } from "../../lib/api";
  import { store } from "../../lib/store.svelte";
  import { t, tp } from "../../lib/i18n";
  import Switch from "../../components/Switch.svelte";
  import Icon from "../../components/Icon.svelte";

  // The local proxy: ports, credentials, UDP, the HTTP port, sharing on the local network.
  let { settings }: { settings: engine.Settings } = $props();
  const credentialOk = /^[\x21-\x7e]{1,255}$/;

  // The form starts from the saved values (the parent re-creates it when they change).
  const init = untrack(() => settings.inbound);
  let port = $state(String(init.socks_port));
  let user = $state(init.user);
  let pass = $state(init.pass);
  let udp = $state(init.udp);
  let httpOn = $state(init.http_port !== 0);
  let httpPort = $state(init.http_port ? String(init.http_port) : "");
  let listen = $state(init.listen);
  let showPass = $state(false);
  let lan = $state<string[]>([]);
  Desktop.LANAddresses().then((l) => (lan = l ?? []));

  const dirty = $derived(
    port !== String(settings.inbound.socks_port) || user !== settings.inbound.user || pass !== settings.inbound.pass ||
      udp !== settings.inbound.udp || listen !== settings.inbound.listen ||
      (httpOn ? httpPort : "") !== (settings.inbound.http_port ? String(settings.inbound.http_port) : ""),
  );
  // The saved proxy as a link for apps (moved here from Connect): password hidden until shown.
  let showLink = $state(false);
  const ib = $derived(settings.inbound);
  const socksLink = (full: boolean) => `socks5://${ib.user}:${full ? ib.pass : "••••••••"}@${ib.listen}:${ib.socks_port}`;
  const httpLink = $derived(ib.http_port ? `http://${ib.listen}:${ib.http_port}` : "");
  async function copy(text: string) {
    await Clipboard.SetText(text);
    store.toast(t("share_copied"));
  }

  const credBad = $derived(!credentialOk.test(user) || !credentialOk.test(pass));

  // Applied as you go, like every other setting: text fields when they lose focus or on Enter, switches and
  // Random at once. An invalid value is not applied (the field shows it).
  function apply() {
    if (dirty && !credBad) void save();
  }
  const enter = (e: KeyboardEvent) => e.key === "Enter" && (e.currentTarget as HTMLInputElement).blur();

  async function save() {
    const ns: engine.Settings = {
      ...settings,
      inbound: { ...settings.inbound, socks_port: Number(port) || 0, user, pass, udp, listen, http_port: httpOn ? Number(httpPort) || 0 : 0 },
    };
    await store.act(() => Core.SetSettings(ns), t("saved"));
  }
  async function toggleHttp(on: boolean) {
    httpOn = on;
    if (on && !httpPort) httpPort = String(await Core.RandomPort(Number(port) || 0));
    apply();
  }
</script>

<div class="card">
  <h3>{t("local_proxy")}</h3>
  <div class="link">
    <span class="mono grow ellipsis selectable">{socksLink(showLink)}</span>
    <button class="btn icon flat" title={showLink ? t("hide") : t("show")} onclick={() => (showLink = !showLink)}><Icon name={showLink ? "eyeoff" : "eye"} size={18} /></button>
    <button class="btn outline small" onclick={() => copy(socksLink(true))}><Icon name="copy" size={16} />SOCKS5</button>
    {#if httpLink}<button class="btn outline small" title={t("d_same_credentials")} onclick={() => copy(httpLink)}><Icon name="copy" size={16} />HTTP</button>{/if}
  </div>
  {#if store.status && store.status.auth_failures > 0}<div class="hint warn">{tp("auth_failures", store.status.auth_failures)}</div>{/if}
  <div class="grid">
    <div class="field"><label for="p-port">{t("socks_port")}</label>
      <div class="row nowrap"><input id="p-port" class="mono" bind:value={port} onblur={apply} onkeydown={enter} />
        <button class="btn" onclick={async () => { port = String(await Core.RandomPort(settings.inbound.http_port)); apply(); }}>{t("random")}</button></div></div>
    <div class="field"><label for="p-user">{t("username")}</label>
      <div class="row nowrap"><input id="p-user" class="mono" class:bad={!credentialOk.test(user)} bind:value={user} onblur={apply} onkeydown={enter} />
        <button class="btn" onclick={async () => { user = await Core.RandomUser(); apply(); }}>{t("random")}</button></div></div>
    <div class="field"><label for="p-pass">{t("password")}</label>
      <div class="row nowrap"><input id="p-pass" class="mono" class:bad={!credentialOk.test(pass)} type={showPass ? "text" : "password"} bind:value={pass} onblur={apply} onkeydown={enter} />
        <button class="btn icon flat" title={showPass ? t("hide") : t("show")} onclick={() => (showPass = !showPass)}><Icon name={showPass ? "eyeoff" : "eye"} /></button>
        <button class="btn" onclick={async () => { pass = await Core.RandomPassword(); apply(); }}>{t("random")}</button></div></div>
  </div>
  {#if credBad}<div class="hint warn">{t("credential_rule")}</div>
  {:else if pass.length < 12}<div class="hint warn">{t("d_password_weak")}</div>{/if}
  <div class="hint">{t("credentials_hint")}</div>
  <Switch label={t("udp")} checked={udp} hint={t("udp_hint")} onchange={(v) => { udp = v; apply(); }} />
  <Switch label={t("http_proxy")} checked={httpOn} hint={t("http_hint")} onchange={toggleHttp} />
  {#if httpOn}
    <div class="field narrow"><label for="p-http">{t("http_port")}</label><input id="p-http" class="mono" bind:value={httpPort} onblur={apply} onkeydown={enter} /></div>
  {/if}
  <Switch label={t("share_lan")} checked={listen !== "127.0.0.1"} hint={lan.length ? t("d_share_lan_hint") : t("d_share_lan_none")}
    disabled={!lan.length && listen === "127.0.0.1"} onchange={(on) => { listen = on ? lan[0] : "127.0.0.1"; apply(); }} />
  {#if listen !== "127.0.0.1"}
    <div class="field narrow"><select bind:value={listen} onchange={apply}>{#each lan.length ? lan : [listen] as a}<option value={a}>{a}</option>{/each}</select></div>
    <div class="hint warn">{t("share_lan_warning")}</div>
  {/if}
  <div class="hint">{t("d_applies_now")}</div>
</div>

<style>
  .link { display: flex; gap: 8px; align-items: center; min-width: 0; background: var(--s); border-radius: 12px; padding: 4px 8px 4px 14px; }
  .link .mono { color: var(--muted); font-size: 13px; }
  .grid { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 10px; }
  .narrow { max-width: 260px; }
</style>
