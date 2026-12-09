<script lang="ts">
  import type { engine } from "../lib/api";
  import { store } from "../lib/store.svelte";
  import { t } from "../lib/i18n";
  import { countryName } from "../lib/format";
  import Icon from "./Icon.svelte";
  import Ping from "./Ping.svelte";
  import ServerTags from "./ServerTags.svelte";
  import Tag from "./Tag.svelte";

  // The server list shared by the Servers page (actions in a ⋮ menu) and the group editor (pick several): servers
  // under a collapsible band per host, the same rows everywhere. Picking several puts a checkbox on every row and the number
  // picked on each band, so a collapsed host still tells. Render it inside a `.sheet`.
  let {
    servers,
    open = false,
    activeId = "",
    selectedId = "",
    picked,
    max = 0,
    onpick,
    onmenu,
  }: {
    /** Servers in display order (already filtered and sorted). */
    servers: engine.ServerView[];
    /** Show every host open, also folded ones (e.g. while a filter is typed). */
    open?: boolean;
    /** The server in use (a check on its row and its host). */
    activeId?: string;
    /** The row shown in the editor (outlined). */
    selectedId?: string;
    /** Multi-pick mode: the picked server ids (checkboxes). */
    picked?: string[];
    /** Multi-pick mode: most servers that can be picked (0 = no limit). */
    max?: number;
    /** Multi-pick: a click on a row toggles it. */
    onpick?: (id: string) => void;
    /** Single list: the row's ⋮ button or a right-click opens its actions (a click on the row does nothing). */
    onmenu?: (id: string, e: MouseEvent) => void;
  } = $props();

  /** Hosts the user folded; all start open. */
  let folded = $state<Record<string, boolean>>({});
  const multi = $derived(picked !== undefined);
  const full = $derived(multi && max > 0 && picked!.length >= max);

  // Groups by host in the order of their first row, so sorting by ping keeps fast hosts on top.
  const groups = $derived.by(() => {
    const m = new Map<string, engine.ServerView[]>();
    for (const s of servers) {
      const k = s.address || "—";
      if (!m.has(k)) m.set(k, []);
      m.get(k)!.push(s);
    }
    return [...m.entries()];
  });
</script>

{#each groups as [host, rows] (host)}
  {@const isOpen = !folded[host] || open}
  {@const count = multi ? rows.filter((r) => picked!.includes(r.id)).length : 0}
  {@const hasOn = multi ? count > 0 : rows.some((r) => r.id === activeId)}
  <button class="hh" class:on={hasOn} aria-expanded={isOpen} title={t(isOpen ? "collapse" : "expand")} onclick={() => (folded[host] = isOpen)}>
    <span class="chev" class:open={isOpen}><Icon name="chevron" size={16} /></span>
    {#if hasOn}<Icon name="check" size={15} />{:else}<Icon name="servers" size={15} />{/if}
    <span class="mono ellipsis host">{host}</span>
    {#if count > 0}<span class="n">{t("picked_of", count, rows.length)}</span>{:else}<span class="n">{rows.length}</span>{/if}
    <span class="grow"></span>
    {#if !isOpen}<span class="sum">{#each [...new Set(rows.map((r) => r.protocol))] as p}<Tag text={p === "shadowsocks" ? "SS" : p.toUpperCase()} />{/each}</span>{/if}
    {#if rows[0].host_country}<span class="ccpill"><span class="cc">{rows[0].host_country.toUpperCase()}</span><span class="ccname">{countryName(rows[0].host_country)}</span></span>{/if}
  </button>
  {#if isOpen}
    {#each rows as s (s.id)}
      {@const ping = { cc: s.last && (!s.last.error || s.last.error === "stalled") ? (s.last.country ?? "") : "", ms: s.last?.ms ?? 0, error: s.last?.error ?? "", title: s.last?.ip ?? "" }}
      {#if multi}
        {@const on = picked!.includes(s.id)}
        <label class="tr pick" class:active={on} class:off={!on && full}>
          <span class="nm"><input type="checkbox" checked={on} disabled={!on && full} onchange={() => onpick?.(s.id)} /><span class="ellipsis">{s.name}</span></span>
          <span class="pl"><ServerTags protocol={s.protocol} security={s.security} network={s.network} /></span>
          <span class="port mono">{s.port || ""}</span>
          <span class="pg"><Ping {...ping} testing={!!store.testing[`s:${s.id}`]} ontest={() => store.test("", s.id)} /></span>
        </label>
      {:else}
        {@const on = s.id === activeId}
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div class="tr m" class:active={on} class:sel={selectedId === s.id} oncontextmenu={(e) => { e.preventDefault(); onmenu?.(s.id, e); }}>
          <span class="nm">{#if on}<Icon name="check" size={16} />{/if}<span class="ellipsis">{s.name}</span></span>
          <span class="pl"><ServerTags protocol={s.protocol} security={s.security} network={s.network} /></span>
          <span class="port mono">{s.port || ""}</span>
          <span class="pg"><Ping {...ping} testing={!!store.testing[`s:${s.id}`]} ontest={() => store.test("", s.id)} /></span>
          <button class="btn icon flat mn" title={t("more_actions")} onclick={(e) => onmenu?.(s.id, e)}><Icon name="more" size={18} /></button>
        </div>
      {/if}
    {/each}
  {/if}
{/each}

<style>
  .pick { cursor: pointer; }
  .pick input { margin: 0 2px 0 0; flex: none; width: 16px; height: 16px; accent-color: var(--primary); }
  .pick.active input { accent-color: var(--on-primary-c); }
  .pick.off { opacity: .55; cursor: default; }
</style>
