<script lang="ts">
  import { Clipboard } from "@wailsio/runtime";
  import { Core, type engine } from "../lib/api";
  import { store } from "../lib/store.svelte";
  import { t } from "../lib/i18n";
  import { countryName } from "../lib/format";
  import { errorText } from "../lib/errors";
  import Icon from "../components/Icon.svelte";
  import Ping from "../components/Ping.svelte";
  import ServerTags from "../components/ServerTags.svelte";
  import ServerEditor from "../components/ServerEditor.svelte";
  import ChainEditor from "../components/ChainEditor.svelte";
  import GroupEditor from "../components/GroupEditor.svelte";
  import Tag from "../components/Tag.svelte";
  import ShareDialog from "../components/ShareDialog.svelte";
  import Modal from "../components/Modal.svelte";

  // Servers & chains: one sheet of one-line rows (chains, groups, then servers under a band per host); the
  // selected row's editor on the right. Click selects, double-click connects through it.
  let selKind = $state<"server" | "chain" | "group">("server");
  let selected = $state<string | null>(null); // id, or "" for a new item
  let filter = $state("");
  let sort = $state<"name" | "ping">("name");
  let addOpen = $state(false);
  let sharing = $state<{ kind: "server" | "chain" | "group"; id: string; name: string; withAmnezia: boolean } | null>(null);
  let deleting = $state<{ kind: "server" | "chain" | "group"; id: string; name: string } | null>(null);
  let pasteOpen = $state(false);
  let sharingAll = $state(false);
  let pasteText = $state("");
  /** Hosts whose servers are shown; all start collapsed (a filter opens them all). */
  let expanded = $state<Record<string, boolean>>({});

  const st = $derived(store.status);
  const q = $derived(filter.trim().toLowerCase());

  function pingKey(l?: engine.TestResult | null): number {
    if (!l) return 1e9 - 1; // untested after tested, failures last
    return l.error ? 1e9 : (l.ms ?? 0);
  }

  const servers = $derived.by(() => {
    const list = store.servers.filter((s) => !q || `${s.name} ${s.address} ${s.protocol}`.toLowerCase().includes(q));
    return [...list].sort((a, b) => (sort === "ping" ? pingKey(a.last) - pingKey(b.last) : 0) || a.name.localeCompare(b.name));
  });
  // Groups by host in the order of their best row, so sorting by ping keeps fast hosts on top.
  const groups = $derived.by(() => {
    const m = new Map<string, engine.ServerView[]>();
    for (const s of servers) {
      const k = s.address || "—";
      if (!m.has(k)) m.set(k, []);
      m.get(k)!.push(s);
    }
    return [...m.entries()];
  });
  const chains = $derived.by(() => {
    const list = store.chains.filter((c) => !q || `${c.name} ${(c.hops ?? []).map((h) => h.name).join(" ")}`.toLowerCase().includes(q));
    return [...list].sort((a, b) => (sort === "ping" ? pingKey(a.last) - pingKey(b.last) : 0) || a.name.localeCompare(b.name));
  });

  const selServer = $derived(selKind === "server" && selected ? store.servers.find((s) => s.id === selected) : undefined);
  const amneziaReady = $derived(!!st?.has_key && !!st?.has_gateway_key);

  function pick(kind: "server" | "chain" | "group", id: string) {
    selKind = kind;
    selected = id;
  }
  /** A hop's country: Amnezia's location, or the country of the server's address ("" when unknown). */
  const hopCC = (h: engine.HopInfo) =>
    h.kind === "amnezia" ? (h.country ?? "") : (store.servers.find((s) => s.id === h.server)?.host_country ?? "");
  const onlyAmnezia = (c: engine.ChainInfo) => (c.hops ?? []).length > 0 && (c.hops ?? []).every((h) => h.kind === "amnezia");
  /** The chain's protocols, e.g. "VLESS · Trojan". */
  const protos = (c: engine.ChainInfo) =>
    [...new Set((c.hops ?? []).filter((h) => h.protocol).map((h) => (h.protocol === "shadowsocks" ? "SS" : h.protocol!.toUpperCase())))].join(" · ");
  const exitCC = (l?: engine.TestResult | null) => (l && !l.error ? (l.country ?? "") : "");

  async function connectServer(id: string) {
    await store.act(() => Core.SetActiveServer(id));
  }
  async function connectChain(id: string) {
    await store.act(() => Core.SetActiveChain(id));
  }
  async function connectGroup(id: string) {
    await store.act(() => Core.SetActiveGroup(id));
  }

  // Interleaved by entry host, so tests running at once go to different servers: several TLS handshakes to one
  // server name in a burst can make DPI freeze it (D45; the core also gives each host one test at a time).
  function testAll() {
    const addr = (id?: string) => store.servers.find((s) => s.id === id)?.address ?? "";
    const items = [
      ...chains.filter((c) => !c.error).map((c) => {
        const h = c.hops?.[0];
        return { host: h?.kind === "amnezia" ? "amnezia" : addr(h?.server), chain: c.id, server: "" };
      }),
      ...store.groups.map((g) => ({ host: addr(g.members?.[0]?.server), chain: `group:${g.id}`, server: "" })),
      ...servers.map((s) => ({ host: s.address ?? "", chain: "", server: s.id })),
    ];
    const byHost = new Map<string, { chain: string; server: string }[]>();
    for (const { host, ...it } of items) byHost.set(host, [...(byHost.get(host) ?? []), it]);
    const lists = [...byHost.values()];
    const order: { chain: string; server: string }[] = [];
    for (let i = 0; lists.some((l) => i < l.length); i++) for (const l of lists) if (i < l.length) order.push(l[i]);
    void store.testAll(order);
  }

  async function confirmDelete() {
    const d = deleting!;
    deleting = null;
    const ok = await store.act(() =>
      (d.kind === "server" ? Core.RemoveServer(d.id) : d.kind === "group" ? Core.DeleteGroup(d.id) : Core.DeleteChain(d.id)).then(() => true));
    if (ok && selected === d.id) selected = null;
  }

  async function importClipboard() {
    addOpen = false;
    const text = (await Clipboard.Text()) ?? "";
    if (text.trim()) store.importText = text;
    else store.toast(t("d_clipboard_empty"), true);
  }

</script>

<div class="page">
  <div class="row nowrap head">
    <h1 class="grow">{t("d_nav_servers")}</h1>
    <div class="seg" title={t("d_sort")}>
      <button class:on={sort === "name"} onclick={() => (sort = "name")}>{t("sort_name")}</button>
      <button class:on={sort === "ping"} onclick={() => (sort = "ping")}>{t("sort_ping")}</button>
    </div>
    <input class="filter" placeholder={t("d_filter")} bind:value={filter} />
    <button class="btn icon flat" title={t("test_all")} class:spin={store.testingAll} disabled={store.testingAll || (!store.servers.length && !store.chains.length)} onclick={testAll}><Icon name="refresh" size={20} /></button>
    <button class="btn icon flat" title={t("share_all")} disabled={!store.servers.length && !store.chains.length} onclick={() => (sharingAll = true)}><Icon name="share" size={20} /></button>
    <div class="menuwrap">
      <button class="btn p" onclick={() => (addOpen = !addOpen)}><Icon name="plus" size={18} />{t("add")}</button>
      {#if addOpen}
        <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
        <div class="scrim" onclick={() => (addOpen = false)}></div>
        <div class="menu right">
          <button onclick={() => { addOpen = false; pick("chain", ""); }}><Icon name="routes" />{t("chain_new")}</button>
          {#if store.servers.length >= 2}<button onclick={() => { addOpen = false; pick("group", ""); }}><Icon name="servers" />{t("group_new")}</button>{/if}
          <button onclick={() => { addOpen = false; pick("server", ""); }}><Icon name="edit" />{t("d_new_server")}</button>
          <button onclick={importClipboard}><Icon name="import" />{t("import_clipboard")}</button>
          <button onclick={() => { addOpen = false; pasteText = ""; pasteOpen = true; }}><Icon name="link" />{t("import_links")}</button>
        </div>
      {/if}
    </div>
  </div>

  <div class="split">
    <div class="lists">
      <div class="sheet">
        <div class="sh"><span class="grow">{t("d_chains_title")}</span><span class="n">{chains.length}</span></div>
        {#if !store.chains.length}
          <div class="hint">{t("chain_none")}</div>
        {:else}
          {#each chains as c (c.id)}
            {@const on = c.active && !st?.server_id}
            <button class="tr" class:active={on} class:sel={selKind === "chain" && selected === c.id}
              onclick={() => pick("chain", c.id)} ondblclick={() => !c.error && connectChain(c.id)}>
              <span class="nm">{#if on}<Icon name="check" size={16} />{/if}<span class="ellipsis">{c.name}</span></span>
              <span class="pl sub">
                {#each c.hops ?? [] as h, i}
                  {#if i > 0}<span class="dim">→</span>{/if}
                  {#if h.missing}<span class="warnc">{t("hop_missing")}</span>
                  {:else if hopCC(h)}<span class="cc">{hopCC(h).toUpperCase()}</span>
                  {:else}<span class="ccdot" title={h.name}></span>{/if}
                {/each}
                {#if onlyAmnezia(c)}<span class="dim pr ellipsis">{countryName(c.hops?.[0]?.country ?? "") || "Amnezia"}</span>
                {:else if protos(c)}<span class="dim pr ellipsis">{protos(c)}</span>{/if}
                {#if c.error}<span class="warnc ellipsis">· {t("chain_cannot_run")}</span>{/if}
              </span>
              <span></span>
              <span class="pg"><Ping cc={exitCC(c.last)} ms={c.last?.ms ?? 0} error={c.last?.error ?? ""} testing={!!store.testing[`c:${c.id}`]} title={c.last?.ip ?? ""} ontest={c.error ? undefined : () => store.test(c.id, "")} /></span>
            </button>
          {/each}
        {/if}

        {#if store.groups.length}
          <div class="sh"><span class="grow">{t("selector_groups")}</span><span class="n">{store.groups.length}</span></div>
          {#each store.groups as g (g.id)}
            {@const on = st?.group_id === g.id}
            <button class="tr" class:active={on} class:sel={selKind === "group" && selected === g.id}
              onclick={() => pick("group", g.id)} ondblclick={() => connectGroup(g.id)}
              >
              <span class="nm">{#if on}<Icon name="check" size={16} />{/if}<span class="ellipsis">{g.name}</span></span>
              <span class="pl sub"><Tag text={t("d_group_size", g.members?.length ?? 0)} tone="blue" /><Tag text={t(g.strategy === "any" ? "group_any" : "group_fastest")} />
                <span class="dim ellipsis">{(g.members ?? []).map((m) => m.name).join(" · ")}</span></span>
              <span></span>
              <span class="pg"><Ping cc={g.last && !g.last.error ? (g.last.country ?? "") : ""} ms={g.last?.ms ?? 0} error={g.last?.error ?? ""} testing={!!store.testing[`c:group:${g.id}`]} title={g.last?.ip ?? ""} ontest={() => store.test(`group:${g.id}`, "")} /></span>
            </button>
          {/each}
        {/if}

        <div class="sh"><span class="grow">{t("selector_servers")}</span><span class="n">{servers.length}</span></div>
        {#if !store.servers.length}
          <div class="hint">{t("selector_no_servers")} {t("d_paste_hint")}</div>
        {/if}
        {#each groups as [host, rows] (host)}
          {@const open = !!expanded[host] || !!q}
          {@const hasOn = rows.some((r) => st?.server_id === r.id)}
          <button class="hh" class:on={hasOn} aria-expanded={open} title={t(open ? "collapse" : "expand")} onclick={() => (expanded[host] = !expanded[host])}>
            <span class="chev" class:open><Icon name="chevron" size={16} /></span>
            {#if hasOn}<Icon name="check" size={15} />{:else}<Icon name="servers" size={15} />{/if}
            <span class="mono ellipsis host">{host}</span>
            <span class="n">{rows.length}</span>
            <span class="grow"></span>
            {#if !open}<span class="sum">{#each [...new Set(rows.map((r) => r.protocol))] as p}<Tag text={p === "shadowsocks" ? "SS" : p.toUpperCase()} />{/each}</span>{/if}
            {#if rows[0].host_country}<span class="ccpill"><span class="cc">{rows[0].host_country.toUpperCase()}</span>{countryName(rows[0].host_country)}</span>{/if}
          </button>
          {#if open}
          {#each rows as s (s.id)}
            {@const on = st?.server_id === s.id}
            <button class="tr" class:active={on} class:sel={selKind === "server" && selected === s.id}
              onclick={() => pick("server", s.id)} ondblclick={() => connectServer(s.id)}>
              <span class="nm">{#if on}<Icon name="check" size={16} />{/if}<span class="ellipsis">{s.name}</span></span>
              <span class="pl"><ServerTags protocol={s.protocol} security={s.security} network={s.network} /></span>
              <span class="port mono">{s.port || ""}</span>
              <span class="pg"><Ping cc={s.last && !s.last.error ? (s.last.country ?? "") : ""} ms={s.last?.ms ?? 0} error={s.last?.error ?? ""} testing={!!store.testing[`s:${s.id}`]} title={s.last?.ip ?? ""} ontest={() => store.test("", s.id)} /></span>
            </button>
          {/each}
          {/if}
        {/each}

        {#if amneziaReady}
          <div class="hh amz">
            <Icon name="globe" size={15} />
            <span class="host">Amnezia Premium</span>
            <span class="grow"></span>
            {#if st?.country}<span class="ccpill"><span class="cc">{st.country.toUpperCase()}</span>{st.country_name || countryName(st.country)}</span>{/if}
            <button class="btn flat sm" onclick={() => (store.page = "settings")}>{t("amnezia_settings")}</button>
          </div>
        {/if}
      </div>
    </div>

    <aside class="panel island">
      {#if selected === null}
        <div class="hint">{t("d_servers_panel_hint")} {t("d_chains_panel_hint")}</div>
      {:else if selKind === "server"}
        <div class="row nowrap">
          <h2 class="grow ellipsis">{selServer?.name ?? t("add_server")}</h2>
          {#if selServer}
            <button class="btn icon flat" title={t("test")} disabled={!!store.testing[`s:${selServer.id}`]} onclick={() => store.test("", selServer.id)}><Icon name="test" size={18} /></button>
            <button class="btn icon flat" title={t("share")} onclick={() => (sharing = { kind: "server", id: selServer.id, name: selServer.name, withAmnezia: false })}><Icon name="share" size={18} /></button>
            <button class="btn icon flat danger" title={t("delete")} onclick={() => (deleting = { kind: "server", id: selServer.id, name: selServer.name })}><Icon name="trash" size={18} /></button>
          {/if}
        </div>
        {#if selServer?.used_in?.length}<div class="hint">{t("d_used_in", selServer.used_in.join(", "))}</div>{/if}
        {#if selServer && st?.server_id !== selServer.id}
          <button class="btn" onclick={() => connectServer(selServer.id)}><Icon name="swap" size={18} />{t("d_connect_through_this")}</button>
        {/if}
        {#key selected}
          <ServerEditor id={selected} onsaved={(id) => { store.toast(t("srv_saved")); selected = id; }} oncancel={selected ? undefined : () => (selected = null)} />
        {/key}
      {:else if selKind === "group"}
        {#key selected}
          <GroupEditor id={selected}
            onsaved={(id) => (selected = id)}
            onshare={(g) => (sharing = { kind: "group", id: g.id, name: g.name, withAmnezia: false })}
            ondelete={(g) => (deleting = { kind: "group", id: g.id, name: g.name })}
            oncancel={() => (selected = null)} />
        {/key}
      {:else}
        {#key selected}
          <ChainEditor id={selected}
            onsaved={(id) => (selected = id)}
            onshare={(c) => (sharing = { kind: "chain", id: c.id, name: c.name, withAmnezia: (c.hops ?? []).some((h) => h.kind === "amnezia") })}
            ondelete={(c) => (deleting = { kind: "chain", id: c.id, name: c.name })}
            oncancel={() => (selected = null)} />
        {/key}
      {/if}
    </aside>
  </div>
</div>

{#if sharing}<ShareDialog {...sharing} onclose={() => (sharing = null)} />{/if}
{#if sharingAll}<ShareDialog kind="all" onclose={() => (sharingAll = false)} />{/if}
{#if deleting}
  <Modal title={deleting.kind === "server" ? t("delete_server_q", deleting.name) : deleting.kind === "group" ? t("group_delete_q", deleting.name) : t("chain_delete_q", deleting.name)} onclose={() => (deleting = null)}>
    <div class="muted">{t("d_delete_text")}</div>
    {#snippet actions()}
      <button class="btn flat" onclick={() => (deleting = null)}>{t("cancel")}</button>
      <button class="btn p" onclick={confirmDelete}>{t("delete")}</button>
    {/snippet}
  </Modal>
{/if}
{#if pasteOpen}
  <Modal title={t("import_links")} onclose={() => (pasteOpen = false)} width={600}>
    <textarea rows="10" bind:value={pasteText} placeholder={t("server_link")}></textarea>
    <div class="hint">{t("srv_link_hint")}</div>
    {#snippet actions()}
      <button class="btn flat" onclick={() => (pasteOpen = false)}>{t("cancel")}</button>
      <button class="btn p" disabled={!pasteText.trim()} onclick={() => { pasteOpen = false; store.importText = pasteText; }}>{t("d_next")}</button>
    {/snippet}
  </Modal>
{/if}

<style>
  .page { display: grid; gap: 16px; grid-template-rows: auto 1fr; height: 100%; min-height: 0; }
  .head { gap: 12px; }
  .filter { width: 220px; border-radius: 20px; padding: 0 16px; background: var(--s); border-color: transparent; }
  .split { display: grid; grid-template-columns: minmax(0, 1fr) minmax(300px, 380px); gap: 16px; min-height: 0; }
  .lists { overflow: auto; min-width: 0; padding-right: 2px; }
  /* One sheet, one-line rows in columns (name, pills, port, ping); sections and hosts are header bands. */
  .sheet { background: var(--s-lowest); border-radius: 20px; padding: 4px 0 8px; font-size: 13.5px; }
  .sh { display: flex; align-items: baseline; gap: 8px; padding: 14px 16px 6px; font: 600 15px/20px var(--ui); color: var(--primary); }
  .sh:not(:first-child) { margin-top: 6px; border-top: 1px solid var(--line); }
  .n { font: 500 11px/16px var(--ui); background: var(--s-high); color: var(--muted); border-radius: 6px; padding: 0 6px; }
  .hh { border: 0; font: inherit; cursor: pointer; width: calc(100% - 16px); text-align: left;
    position: sticky; top: 0; z-index: 1; display: flex; align-items: center; gap: 8px; margin: 6px 8px 2px; padding: 0 8px 0 10px;
    height: 32px; border-radius: 10px; background: var(--s-high); color: var(--muted); }
  .hh:hover { box-shadow: inset 0 0 0 100px var(--state); }
  .hh.on { background: var(--primary-c); color: var(--on-primary-c); }
  .hh.on .host { color: inherit; }
  .chev { display: inline-grid; transition: transform .15s; }
  .chev.open { transform: rotate(90deg); }
  .sum { display: inline-flex; gap: 3px; }
  .hh .host { color: var(--ink); font-weight: 600; font-size: 13px; }
  .hh.amz { background: var(--tertiary-c); color: var(--on-tertiary-c); }
  .hh.amz .host { color: inherit; font-family: var(--ui); }
  .hh .btn.sm { height: 26px; padding: 0 10px; font-size: 12.5px; }
  .tr { border: 0; background: transparent; color: inherit; text-align: left; cursor: pointer; font: inherit; width: calc(100% - 12px); margin: 0 6px;
    display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 3fr) 44px 92px; gap: 10px; align-items: center;
    height: 36px; padding: 0 10px; border-radius: 10px; }
  .tr:hover { box-shadow: inset 0 0 0 100px var(--state); }
  .tr.active { background: var(--primary-c); color: var(--on-primary-c); }
  .tr .nm { display: flex; gap: 6px; align-items: center; min-width: 0; font-weight: 500; }
  .tr .nm :global(svg) { flex: none; }
  .pl { display: flex; gap: 4px; align-items: center; min-width: 0; overflow: hidden; white-space: nowrap; }
  .pl :global(.tags) { flex-wrap: nowrap; }
  .port { text-align: right; color: var(--muted); font-size: 12px; }
  .pg { display: flex; justify-content: flex-end; }
  .sel { outline: 2px solid var(--primary); outline-offset: -2px; }
  /* An unknown country: a grey dot where the code would be. */
  .ccdot { display: inline-grid; place-items: center; width: 22px; height: 16px; border-radius: 4px; background: var(--s-highest); flex: none; }
  .ccdot::after { content: ""; width: 4px; height: 4px; border-radius: 2px; background: var(--outline); }
  /* Pills on the selected (primary container) row: a light tint of its text colour, readable in both themes. */
  .tr.active :global(.pill), .tr.active :global(.ping) { background: color-mix(in srgb, var(--on-primary-c) 14%, transparent); color: var(--on-primary-c); }
  .tr.active .port { color: inherit; opacity: .8; }
  .sub { font-size: 12px; }
  .pr { margin-left: 4px; }
  .ccpill { display: inline-flex; gap: 5px; align-items: center; font: 500 12px/16px var(--ui); background: var(--s-lowest); color: var(--muted); border-radius: 8px; padding: 2px 8px 2px 4px; white-space: nowrap; }
  .sheet > .hint { padding: 2px 16px 8px; }
  /* One column that never grows past the panel: a long name is cut, the buttons stay in view. */
  .panel { overflow: auto; overflow-x: hidden; min-height: 0; align-content: start; grid-template-columns: minmax(0, 1fr); }
  /* Test all: the icon turns while tests run (one row testing no longer blocks it). */
  .btn.spin :global(svg) { animation: spin 1s linear infinite; }
  @keyframes spin { to { transform: rotate(360deg); } }
</style>
