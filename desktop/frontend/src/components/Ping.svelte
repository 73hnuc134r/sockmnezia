<script lang="ts">
  import { t } from "../lib/i18n";
  import { errorText } from "../lib/errors";
  // Country code + the last test as a pill; failures dimmed red; nothing when untested and not clickable.
  // With ontest the pill is the test button (click), and its tooltip shows the exit IP of the last test.
  let { ms = 0, error = "", testing = false, title = "", cc = "", ontest }: {
    ms?: number; error?: string; testing?: boolean; title?: string; cc?: string; ontest?: () => void;
  } = $props();
  // Stalled (D57): it connects, but a bigger download stops (throttling); amber, apart from a plain failure.
  const stalled = $derived(!testing && error === "stalled");
  const bad = $derived(!testing && !!error && !stalled);
  // A failure says why (the error code's text), like tapping a failed ping on Android; a stalled one also
  // where it exits.
  const tip = $derived([error && !testing ? errorText({ code: error }) : "", bad ? "" : title, ontest ? t("d_click_to_test") : ""].filter(Boolean).join(" · "));
  function run(e: Event) {
    e.stopPropagation();
    e.preventDefault(); // inside a <label> (group editor) a click would also toggle its checkbox
    if (!testing) ontest?.();
  }
</script>

{#if ontest}
  <span class="ping btn-like" class:bad class:stalled class:withcc={!!cc} title={tip} role="button" tabindex="0"
    onclick={run} ondblclick={(e) => e.stopPropagation()} onkeydown={(e) => (e.key === "Enter" || e.key === " ") && run(e)}>
    {#if cc}<span class="cc">{cc.toUpperCase()}</span>{/if}
    {#if testing}{t("conn_testing")}{:else if stalled}{t("ping_stalled")}{:else if error}{t("ping_failed")}{:else if ms > 0}{t("conn_ping", ms)}{:else}{t("test")}{/if}
  </span>
{:else if testing || error || ms > 0 || cc}
  <span class="ping" class:bad class:stalled class:withcc={!!cc} title={tip}>
    {#if cc}<span class="cc">{cc.toUpperCase()}</span>{/if}
    {#if testing}{t("conn_testing")}{:else if stalled}{t("ping_stalled")}{:else if error}{t("ping_failed")}{:else if ms > 0}{t("conn_ping", ms)}{/if}
  </span>
{/if}

<style>
  .ping { font: 500 12px/16px var(--ui); padding: 3px 8px; border-radius: 8px; white-space: nowrap; display: inline-flex; gap: 5px; align-items: center;
    background: var(--s-high); color: var(--muted); font-variant-numeric: tabular-nums; }
  .withcc { padding-left: 4px; }
  .bad { background: color-mix(in srgb, var(--error) 16%, transparent); color: var(--error); }
  .stalled { background: var(--amber-c); color: var(--on-amber-c); }
  .btn-like { cursor: pointer; }
  .btn-like:hover { box-shadow: inset 0 0 0 100px var(--state); }
</style>
