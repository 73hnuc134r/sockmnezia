<script lang="ts">
  import { onMount } from "svelte";
  import { store, type Page } from "./lib/store.svelte";
  import { t } from "./lib/i18n";
  import Icon from "./components/Icon.svelte";
  import Toasts from "./components/Toasts.svelte";
  import ActionBar from "./components/ActionBar.svelte";
  import ImportDialog from "./components/ImportDialog.svelte";
  import { Clipboard } from "@wailsio/runtime";
  import Connect from "./pages/Connect.svelte";
  import Servers from "./pages/Servers.svelte";
  import Routing from "./pages/Routing.svelte";
  import Logs from "./pages/Logs.svelte";
  import Settings from "./pages/Settings.svelte";
  import Stats from "./pages/Stats.svelte";

  onMount(() => void store.init());

  const nav: { id: Page; icon: string; label: string }[] = [
    { id: "connect", icon: "home", label: "d_nav_connect" },
    { id: "servers", icon: "servers", label: "d_nav_servers_short" },
    { id: "routing", icon: "routes", label: "title_routing" },
    { id: "stats", icon: "chart", label: "title_stats" },
    { id: "logs", icon: "log", label: "title_logs" },
    { id: "settings", icon: "gear", label: "title_settings" },
  ];
  // Ctrl+V anywhere outside a text field imports links, a shared chain or an outbound JSON (with a preview).
  async function onkey(e: KeyboardEvent) {
    if (!(e.ctrlKey || e.metaKey) || e.key.toLowerCase() !== "v" || store.importText !== null) return;
    const el = e.target as HTMLElement | null;
    if (el && (el.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(el.tagName))) return;
    e.preventDefault();
    const text = (await Clipboard.Text()) ?? "";
    if (text.trim()) store.importText = text;
  }

  const st = $derived(store.status);

  // Backup for the CSS rule above: the webview's own menu (Inspect, Print, Reload) is never shown, except in
  // text fields and on selected text, where it offers cut/copy/paste.
  function oncontext(e: MouseEvent) {
    const el = e.target as HTMLElement | null;
    if (el && (el.isContentEditable || ["INPUT", "TEXTAREA"].includes(el.tagName))) return;
    if (window.getSelection()?.toString()) return;
    e.preventDefault();
  }
</script>

<svelte:window onkeydown={onkey} oncontextmenu={oncontext} />
<div class="shell">
  <nav class="rail">
    {#each nav as n}
      {#if n.id === "settings"}<span class="grow"></span>{/if}
      <button class="nav" class:on={store.page === n.id} onclick={() => (store.page = n.id)}>
        <span class="ind"><Icon name={n.icon} size={22} />{#if n.id === "connect" && st?.running}<span class="led"></span>{/if}</span>
        <span class="lbl">{t(n.label)}</span>
      </button>
    {/each}
  </nav>
  <div class="area">
    <main class="main" class:fill={store.page === "servers"}>
      {#if store.page === "connect"}<Connect />
      {:else if store.page === "servers"}<Servers />
      {:else if store.page === "stats"}<Stats />
      {:else if store.page === "routing"}<Routing />
      {:else if store.page === "logs"}<Logs />
      {:else}<Settings />{/if}
    </main>
    <ActionBar />
  </div>
</div>
<Toasts />
{#if store.importText !== null}
  <ImportDialog text={store.importText} onclose={() => (store.importText = null)} ondone={() => (store.page = "servers")} />
{/if}

<style>
  .shell { display: grid; grid-template-columns: 88px 1fr; height: 100vh; background: var(--s); }
  .rail { display: flex; flex-direction: column; align-items: center; gap: 4px; padding: 20px 0 16px; min-height: 0; overflow: auto; }
  .nav { display: flex; flex-direction: column; align-items: center; gap: 4px; background: transparent; border: 0; cursor: pointer; color: var(--muted); padding: 4px 0 6px; width: 80px; }
  .ind { position: relative; width: 56px; height: 32px; border-radius: 16px; display: grid; place-items: center; }
  .nav:hover .ind { background: var(--state); }
  .nav.on { color: var(--ink); }
  .nav.on .ind { background: var(--secondary-c); color: var(--on-secondary-c); }
  .lbl { font: 500 12px/16px var(--ui); text-align: center; max-width: 80px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .nav.on .lbl { font-weight: 600; }
  .led { position: absolute; top: 4px; right: 14px; width: 8px; height: 8px; border-radius: 50%; background: var(--primary); box-shadow: 0 0 0 2px var(--s); }
  .grow { flex: 1; }
  /* The page area: the page scrolls, the action bar under it stays (every page, the full width). */
  .area { display: grid; grid-template-rows: minmax(0, 1fr) auto; gap: 12px; padding: 12px 12px 12px 0; min-width: 0; min-height: 0; height: 100vh; }
  .main { background: var(--surface); border-radius: var(--r-island); padding: 28px 32px 20px; overflow: auto; min-width: 0; min-height: 0; }
  .main.fill { display: grid; }
  /* Pages fade and rise in when opened instead of appearing at once (D43). */
  .main > :global(*) { animation: pagein 180ms cubic-bezier(0.2, 0, 0, 1); }
  @keyframes pagein { from { opacity: 0; transform: translateY(6px); } to { opacity: 1; transform: none; } }
  @media (prefers-reduced-motion: reduce) { .main > :global(*) { animation: none; } }
</style>
