<script lang="ts">
  import { Core, type engine } from "../lib/api";
  import { store } from "../lib/store.svelte";
  import { t } from "../lib/i18n";
  import Icon from "./Icon.svelte";
  import Ping from "./Ping.svelte";
  import ServerList from "./ServerList.svelte";

  // Builds or edits a server group (D46; id = "" for a new one): a name, how a live server is chosen, 2–8 servers.
  let { id, onsaved, onshare, ondelete, oncancel }: {
    id: string;
    onsaved: (id: string) => void;
    onshare: (g: engine.GroupInfo) => void;
    ondelete: (g: engine.GroupInfo) => void;
    oncancel: () => void;
  } = $props();

  const MaxGroup = 8; // xrayconf.MaxGroup
  const saved = $derived(store.groups.find((g) => g.id === id));
  const initial = store.groups.find((g) => g.id === id);
  let name = $state(initial?.name ?? "");
  let strategy = $state(initial?.strategy ?? "fastest");
  let members = $state<string[]>((initial?.members ?? []).map((m) => m.server ?? "").filter(Boolean));
  const valid = $derived(members.length >= 2 && members.length <= MaxGroup);
  const st = $derived(store.status);

  /** Moves a member in the priority order. */
  function move(from: number, to: number) {
    if (to < 0 || to >= members.length || from === to) return;
    const m = [...members];
    m.splice(to, 0, m.splice(from, 1)[0]);
    members = m;
  }

  // Dragging a row's handle in the priority order (pointer events: no HTML5 drag-and-drop, which the webview may
  // take for file drops). The row moves to wherever the pointer is over another row.
  let dragging = $state<string | null>(null);
  let orderEl = $state<HTMLElement | null>(null);
  function dragStart(e: PointerEvent, sid: string) {
    dragging = sid;
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
  }
  function dragMove(e: PointerEvent) {
    if (!dragging || !orderEl) return;
    const rows = [...orderEl.querySelectorAll<HTMLElement>(".ord")];
    const to = rows.findIndex((r) => { const b = r.getBoundingClientRect(); return e.clientY >= b.top && e.clientY < b.bottom; });
    const from = members.indexOf(dragging);
    if (to >= 0 && from >= 0 && to !== from) move(from, to);
  }

  function toggle(sid: string) {
    if (members.includes(sid)) members = members.filter((m) => m !== sid);
    else if (members.length < MaxGroup) members = [...members, sid];
  }

  async function save(use: boolean) {
    const g: engine.Group = { id, name, members, strategy };
    const newID = await store.act(() => Core.SaveGroup(g), t("group_saved"));
    if (!newID) return;
    if (use) await store.act(() => Core.SetActiveGroup(newID));
    onsaved(newID);
  }
</script>

<div class="ge">
  <div class="row nowrap">
    <h2 class="grow ellipsis">{id ? (saved?.name ?? "") : t("group_new")}</h2>
    {#if saved}
      <button class="btn icon flat" title={t("test")} disabled={!!store.testing[`c:group:${id}`]} onclick={() => store.test(`group:${id}`, "")}><Icon name="test" /></button>
      <button class="btn icon flat" title={t("share")} onclick={() => onshare(saved)}><Icon name="share" /></button>
      <button class="btn icon flat danger" title={t("delete")} onclick={() => ondelete(saved)}><Icon name="trash" /></button>
    {/if}
  </div>
  <div class="field">
    <label for="g-name">{t("chain_name")}</label>
    <input id="g-name" bind:value={name} placeholder={t("group_name_hint")} />
  </div>
  <div class="field">
    <span class="label">{t("group_strategy")}</span>
    <div class="seg strat">
      <button class:on={strategy === "fastest"} onclick={() => (strategy = "fastest")}>{t("group_fastest")}</button>
      <button class:on={strategy === "any"} onclick={() => (strategy = "any")}>{t("group_any")}</button>
      <button class:on={strategy === "priority"} onclick={() => (strategy = "priority")}>{t("group_priority")}</button>
    </div>
    <span class="hint">{t(strategy === "any" ? "group_any_hint" : strategy === "priority" ? "group_priority_hint" : "group_fastest_hint")}</span>
  </div>
  {#if strategy === "priority" && members.length}
    <!-- The order is the point here, so a flat list without hosts. -->
    <div class="cap">{t("group_order")}</div>
    <div class="hint">{t("group_order_hint")}</div>
    <div class="order" bind:this={orderEl}>
      {#each members as sid, i (sid)}
        {@const s = store.servers.find((x) => x.id === sid)}
        <div class="ord" class:drag={dragging === sid}>
          <span class="handle" title={t("group_drag")} role="button" tabindex="-1"
            onpointerdown={(e) => dragStart(e, sid)} onpointermove={dragMove} onpointerup={() => (dragging = null)} onpointercancel={() => (dragging = null)}><Icon name="drag" size={18} /></span>
          <span class="num">{i + 1}</span>
          <span class="grow ellipsis">{s?.name ?? sid}</span>
          {#if s}
            <Ping cc={s.last && !s.last.error ? (s.last.country ?? "") : ""} ms={s.last?.ms ?? 0} error={s.last?.error ?? ""} testing={!!store.testing[`s:${s.id}`]} title={s.last?.ip ?? ""} ontest={() => store.test("", s.id)} />
          {/if}
          <span class="ud">
            <button class="btn icon flat xs" title={t("move_up")} disabled={i === 0} onclick={() => move(i, i - 1)}><Icon name="up" size={16} /></button>
            <button class="btn icon flat xs" title={t("move_down")} disabled={i === members.length - 1} onclick={() => move(i, i + 1)}><Icon name="down" size={16} /></button>
          </span>
        </div>
      {/each}
    </div>
  {/if}
  <div class="cap">{t("group_members", members.length, MaxGroup)}</div>
  {#if store.servers.length < 2}<div class="hint">{t("group_need_servers")}</div>{/if}
  <div class="sheet">
    <ServerList servers={store.servers} picked={members} max={MaxGroup} onpick={toggle} />
  </div>
  <div class="hint">{t("group_fail_closed")}</div>
  {#if saved?.used_in?.length}<div class="hint">{t("group_used_in", saved.used_in.join(", "))}</div>{/if}
  <div class="row">
    {#if !id}<button class="btn flat" onclick={oncancel}>{t("cancel")}</button>{/if}
    <span class="grow"></span>
    {#if id && st?.group_id !== id}<button class="btn" disabled={!valid} onclick={() => save(true)}>{t("group_use")}</button>{/if}
    <button class="btn p" disabled={!valid} onclick={() => save(false)}>{t("save")}</button>
  </div>
</div>

<style>
  .ge { display: grid; gap: 10px; align-content: start; grid-template-columns: minmax(0, 1fr); min-width: 0; }
  .label { font-size: 12px; color: var(--muted); }
  .sheet { padding: 2px 0 6px; }
  /* Three equal parts across the panel; a label never wraps. */
  .strat { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); }
  .strat button { justify-content: center; padding: 0 8px; white-space: nowrap; font-size: 13px; gap: 4px; }
  .order { display: grid; gap: 2px; user-select: none; }
  .ord { display: flex; gap: 8px; align-items: center; padding: 4px 6px 4px 4px; border-radius: 12px; background: var(--s); min-width: 0; }
  .ord.drag { background: var(--secondary-c); color: var(--on-secondary-c); box-shadow: 0 2px 8px rgb(0 0 0 / .18); }
  .handle { display: inline-grid; place-items: center; width: 28px; height: 32px; cursor: grab; color: var(--muted); touch-action: none; flex: none; }
  .ord.drag .handle { cursor: grabbing; color: inherit; }
  .num { font: 600 13px/16px var(--ui); color: var(--primary); min-width: 14px; text-align: center; }
  .ud { display: inline-flex; flex: none; }
  .btn.xs { width: 28px; height: 28px; }
</style>
