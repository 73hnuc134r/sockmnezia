<script lang="ts">
  import { Core, type engine } from "../lib/api";
  import { store } from "../lib/store.svelte";
  import { t } from "../lib/i18n";
  import Icon from "./Icon.svelte";
  import ServerTags from "./ServerTags.svelte";
  import Ping from "./Ping.svelte";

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
    <div class="seg" style="justify-self:start">
      <button class:on={strategy === "fastest"} onclick={() => (strategy = "fastest")}>{t("group_fastest")}</button>
      <button class:on={strategy === "any"} onclick={() => (strategy = "any")}>{t("group_any")}</button>
    </div>
    <span class="hint">{t(strategy === "any" ? "group_any_hint" : "group_fastest_hint")}</span>
  </div>
  <div class="cap">{t("group_members", members.length, MaxGroup)}</div>
  {#if store.servers.length < 2}<div class="hint">{t("group_need_servers")}</div>{/if}
  <div class="members">
    {#each store.servers as s (s.id)}
      {@const on = members.includes(s.id)}
      <label class="mem" class:on>
        <input type="checkbox" checked={on} disabled={!on && members.length >= MaxGroup} onchange={() => toggle(s.id)} />
        <span class="grow ellipsis">{s.name}</span>
        <ServerTags protocol={s.protocol} security={s.security} network={s.network} port={s.port} />
        <Ping cc={s.last && !s.last.error ? (s.last.country ?? "") : ""} ms={s.last?.ms ?? 0} error={s.last?.error ?? ""} testing={!!store.testing[`s:${s.id}`]} title={s.last?.ip ?? ""} ontest={() => store.test("", s.id)} />
      </label>
    {/each}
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
  .members { display: grid; gap: 2px; }
  .mem { display: flex; gap: 8px; align-items: center; padding: 8px 10px; border-radius: 12px; background: var(--s); cursor: pointer; min-width: 0; }
  .mem.on { background: var(--primary-c); color: var(--on-primary-c); }
  .mem.on :global(.pill), .mem.on :global(.ping) { background: color-mix(in srgb, var(--on-primary-c) 14%, transparent); color: var(--on-primary-c); }
</style>
