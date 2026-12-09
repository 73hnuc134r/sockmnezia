<script lang="ts">
  import { Clipboard } from "@wailsio/runtime";
  import { Core, type engine } from "../lib/api";
  import { store } from "../lib/store.svelte";
  import { t } from "../lib/i18n";
  import { countryName, strategyKey } from "../lib/format";
  import { errorText } from "../lib/errors";
  import Icon from "../components/Icon.svelte";
  import Ping from "../components/Ping.svelte";
  import ServerEditor from "../components/ServerEditor.svelte";
  import ChainEditor from "../components/ChainEditor.svelte";
  import GroupEditor from "../components/GroupEditor.svelte";
  import ServerList from "../components/ServerList.svelte";
  import Tag from "../components/Tag.svelte";
  import ShareDialog from "../components/ShareDialog.svelte";
  import Modal from "../components/Modal.svelte";

  // Servers & chains: one sheet of one-line rows (chains, groups, then servers under a band per host); the editor
  // is a drawer on the right. A click on a row does nothing: its actions (make current, check, share, edit, delete)
  // are in a ⋮ / right-click menu, so switching what the proxy uses is always a deliberate choice.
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
  type Kind = "server" | "chain" | "group";
  /** The open row menu, at the pointer (right-click) or under its ⋮ button. */
  let menu = $state<{ kind: Kind; id: string; x: number; y: number } | null>(null);
  const MenuW = 220, MenuH = 5 * 44 + 12;

  function openMenu(kind: Kind, id: string, e: MouseEvent) {
    e.stopPropagation();
    let x = e.clientX, y = e.clientY;
    if (e.type === "click") {
      const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
      x = r.right - MenuW;
      y = r.bottom + 4;
    }
    x = Math.max(8, Math.min(x, window.innerWidth - MenuW - 8));
    if (y + MenuH > window.innerHeight - 8) y = Math.max(8, y - MenuH - (e.type === "click" ? 40 : 0));
    menu = { kind, id, x, y };
  }
  const menuItem = $derived.by(() => {
    if (!menu) return null;
    const { kind, id } = menu;
    if (kind === "server") {
      const s = store.servers.find((x) => x.id === id);
      return s && { name: s.name, current: st?.server_id === id, canUse: true, testKey: `s:${id}` };
    }
    if (kind === "group") {
      const g = store.groups.find((x) => x.id === id);
      return g && { name: g.name, current: st?.group_id === id, canUse: true, testKey: `c:group:${id}` };
    }
    const c = store.chains.find((x) => x.id === id);
    return c && { name: c.name, current: c.active && !st?.server_id && !st?.group_id, canUse: !c.error, testKey: `c:${id}`, amz: (c.hops ?? []).some((h) => h.kind === "amnezia") };
  });
  async function makeCurrent(kind: Kind, id: string, name: string) {
    await store.act(() => (kind === "server" ? Core.SetActiveServer(id) : kind === "group" ? Core.SetActiveGroup(id) : Core.SetActiveChain(id)), t("now_current", name));
  }
  function runMenu(action: "current" | "test" | "share" | "edit" | "delete") {
    const m = menu!, it = menuItem!;
    menu = null;
    if (action === "current") void makeCurrent(m.kind, m.id, it.name);
    else if (action === "test") void (m.kind === "server" ? store.test("", m.id) : store.test(m.kind === "group" ? `group:${m.id}` : m.id, ""));
    else if (action === "share") sharing = { kind: m.kind, id: m.id, name: it.name, withAmnezia: !!it.amz };
    else if (action === "edit") pick(m.kind, m.id);
    else deleting = { kind: m.kind, id: m.id, name: it.name };
  }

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
  const exitCC = (l?: engine.TestResult | null) => (l && (!l.error || l.error === "stalled") ? (l.country ?? "") : "");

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
      <div class="filterrow">
        <Icon name="search" size={18} />
        <input class="filter" placeholder={t("d_filter")} bind:value={filter} onkeydown={(e) => e.key === "Escape" && (filter = "")} />
        {#if filter}<button class="btn icon flat sm" title={t("d_close")} onclick={() => (filter = "")}><Icon name="close" size={16} /></button>{/if}
      </div>
      <div class="sheet">
        <div class="sh"><span class="grow">{t("d_chains_title")}</span><span class="n">{chains.length}</span></div>
        {#if !store.chains.length}
          <div class="hint">{t("chain_none")}</div>
        {:else}
          {#each chains as c (c.id)}
            {@const on = c.active && !st?.server_id}
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div class="tr m" class:active={on} class:sel={selKind === "chain" && selected === c.id}
              oncontextmenu={(e) => { e.preventDefault(); openMenu("chain", c.id, e); }}>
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
              <button class="btn icon flat mn" title={t("more_actions")} onclick={(e) => openMenu("chain", c.id, e)}><Icon name="more" size={18} /></button>
            </div>
          {/each}
        {/if}

        {#if store.groups.length}
          <div class="sh"><span class="grow">{t("selector_groups")}</span><span class="n">{store.groups.length}</span></div>
          {#each store.groups as g (g.id)}
            {@const on = st?.group_id === g.id}
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div class="tr m" class:active={on} class:sel={selKind === "group" && selected === g.id}
              oncontextmenu={(e) => { e.preventDefault(); openMenu("group", g.id, e); }}>
              <span class="nm">{#if on}<Icon name="check" size={16} />{/if}<span class="ellipsis">{g.name}</span></span>
              <span class="pl sub"><Tag text={t("d_group_size", g.members?.length ?? 0)} tone="blue" /><Tag text={t(strategyKey(g.strategy))} />
                <span class="dim ellipsis">{(g.members ?? []).map((m) => m.name).join(" · ")}</span></span>
              <span></span>
              <span class="pg"><Ping cc={g.last && (!g.last.error || g.last.error === "stalled") ? (g.last.country ?? "") : ""} ms={g.last?.ms ?? 0} error={g.last?.error ?? ""} testing={!!store.testing[`c:group:${g.id}`]} title={g.last?.ip ?? ""} ontest={() => store.test(`group:${g.id}`, "")} /></span>
              <button class="btn icon flat mn" title={t("more_actions")} onclick={(e) => openMenu("group", g.id, e)}><Icon name="more" size={18} /></button>
            </div>
          {/each}
        {/if}

        <div class="sh"><span class="grow">{t("selector_servers")}</span><span class="n">{servers.length}</span></div>
        {#if !store.servers.length}
          <div class="hint">{t("selector_no_servers")} {t("d_paste_hint")}</div>
        {/if}
        <ServerList {servers} open={!!q} activeId={st?.server_id ?? ""} selectedId={selKind === "server" ? (selected ?? "") : ""}
          onmenu={(id, e) => openMenu("server", id, e)} />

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

    {#if selected !== null}
    <!-- The editor slides over the list's right side; the list stays usable (click another row to switch). -->
    <aside class="panel island">
      <button class="btn icon flat close" title={t("d_close")} onclick={() => (selected = null)}><Icon name="close" size={20} /></button>
      {#if selKind === "server"}
        <div class="row nowrap">
          <h2 class="grow ellipsis">{selServer?.name ?? t("add_server")}</h2>
          {#if selServer}
            <button class="btn icon flat" title={t("test")} disabled={!!store.testing[`s:${selServer.id}`]} onclick={() => store.test("", selServer.id)}><Icon name="test" size={18} /></button>
            <button class="btn icon flat" title={t("share")} onclick={() => (sharing = { kind: "server", id: selServer.id, name: selServer.name, withAmnezia: false })}><Icon name="share" size={18} /></button>
            <button class="btn icon flat danger" title={t("delete")} onclick={() => (deleting = { kind: "server", id: selServer.id, name: selServer.name })}><Icon name="trash" size={18} /></button>
          {/if}
        </div>
        {#if selServer?.used_in?.length}<div class="hint">{t("d_used_in", selServer.used_in.join(", "))}</div>{/if}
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
    {/if}
  </div>
</div>
<svelte:window onkeydown={(e) => {
  if (e.key !== "Escape") return;
  if (menu) menu = null;
  else if (selected !== null && !deleting && !sharing && !pasteOpen) selected = null;
}} />

{#if menu && menuItem}
  <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
  <div class="scrim" onclick={() => (menu = null)} oncontextmenu={(e) => { e.preventDefault(); menu = null; }}></div>
  <div class="menu rowmenu" role="menu" style="left: {menu.x}px; top: {menu.y}px; width: {MenuW}px">
    {#if !menuItem.current}<button role="menuitem" disabled={!menuItem.canUse} onclick={() => runMenu("current")}><Icon name="check" />{t("make_current")}</button>{/if}
    <button role="menuitem" disabled={!menuItem.canUse || !!store.testing[menuItem.testKey]} onclick={() => runMenu("test")}><Icon name="test" />{t("test")}</button>
    <button role="menuitem" onclick={() => runMenu("share")}><Icon name="share" />{t("share")}</button>
    <button role="menuitem" onclick={() => runMenu("edit")}><Icon name="edit" />{t("chain_edit")}</button>
    <button role="menuitem" class="danger" onclick={() => runMenu("delete")}><Icon name="trash" />{t("delete")}</button>
  </div>
{/if}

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
  .rowmenu { position: fixed; min-width: 0; }
  .rowmenu button:disabled { opacity: .45; cursor: default; }
  .rowmenu .danger { color: var(--error); }
  .page { display: grid; gap: 16px; grid-template-rows: auto 1fr; height: 100%; min-height: 0; }
  .head { gap: 12px; }
  /* The filter sits on top of the list, across its width. */
  .filterrow { display: flex; align-items: center; gap: 8px; margin-bottom: 10px; padding: 0 6px 0 14px; height: 40px; border-radius: 20px; background: var(--s); color: var(--muted); }
  .filter { flex: 1; min-width: 0; border: 0; background: transparent; padding: 0; height: 100%; color: var(--ink); outline: none; }
  .filterrow:focus-within { box-shadow: inset 0 0 0 2px var(--primary); }
  .filterrow .btn.sm { width: 28px; height: 28px; }
  /* The list takes the whole width; the editor is a drawer over its right side. */
  .split { position: relative; min-height: 0; display: grid; }
  .lists { overflow: auto; min-width: 0; padding-right: 2px; }
  .hh.amz { background: var(--tertiary-c); color: var(--on-tertiary-c); }
  .hh.amz .host { color: inherit; font-family: var(--ui); }
  .hh .btn.sm { height: 26px; padding: 0 10px; font-size: 12.5px; }
  .ccdot { display: inline-grid; place-items: center; width: 22px; height: 16px; border-radius: 4px; background: var(--s-highest); flex: none; }
  .ccdot::after { content: ""; width: 4px; height: 4px; border-radius: 2px; background: var(--outline); }
  .sub { font-size: 12px; }
  .pr { margin-left: 4px; }
  .sheet > .hint { padding: 2px 16px 8px; }
  /* One column that never grows past the panel: a long name is cut, the buttons stay in view. */
  .panel { position: absolute; top: 0; right: 0; bottom: 0; width: min(420px, 100%); z-index: 5; overflow: auto; overflow-x: hidden;
    align-content: start; grid-template-columns: minmax(0, 1fr); box-shadow: var(--shadow-dlg); animation: drawerin 180ms cubic-bezier(0.2, 0, 0, 1); }
  .panel > .close { position: absolute; top: 12px; right: 12px; z-index: 1; }
  /* The editor's own title row leaves room for the close button. */
  .panel > :global(:nth-child(2)) { padding-right: 40px; }
  @keyframes drawerin { from { opacity: 0; transform: translateX(24px); } to { opacity: 1; transform: none; } }
  @media (prefers-reduced-motion: reduce) { .panel { animation: none; } }
  /* Test all: the icon turns while tests run (one row testing no longer blocks it). */
  .btn.spin :global(svg) { animation: spin 1s linear infinite; }
  @keyframes spin { to { transform: rotate(360deg); } }
</style>
