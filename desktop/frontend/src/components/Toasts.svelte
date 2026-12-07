<script lang="ts">
  import { store } from "../lib/store.svelte";
  import { t } from "../lib/i18n";
  import Icon from "./Icon.svelte";
  // Snackbars in the top right corner, newest last; each closes itself after a while or with its ✕.
</script>

<div class="toasts" role="status" aria-live="polite">
  {#each store.toasts as m (m.id)}
    <div class="toast" class:error={m.error}>
      <span class="txt">{m.text}</span>
      <button class="x" title={t("d_close")} aria-label={t("d_close")} onclick={() => store.dismissToast(m.id)}><Icon name="close" size={16} /></button>
    </div>
  {/each}
</div>

<style>
  .toasts { position: fixed; top: 16px; right: 16px; display: grid; gap: 8px; z-index: 50; width: min(400px, calc(100vw - 32px)); }
  .toast { display: flex; gap: 8px; align-items: flex-start; background: var(--on-surface); color: var(--s); border-radius: 12px;
    padding: 10px 6px 10px 16px; box-shadow: var(--shadow-dlg); animation: toastin 160ms cubic-bezier(0.2, 0, 0, 1); }
  .toast.error { background: var(--error-c); color: var(--on-error-c); }
  .txt { flex: 1; min-width: 0; white-space: pre-line; overflow-wrap: anywhere; padding-top: 2px; }
  .x { flex: none; display: grid; place-items: center; width: 28px; height: 28px; border: 0; border-radius: 14px; background: transparent;
    color: inherit; cursor: pointer; opacity: .75; }
  .x:hover { opacity: 1; background: color-mix(in srgb, currentColor 14%, transparent); }
  @keyframes toastin { from { opacity: 0; transform: translateX(12px); } to { opacity: 1; transform: none; } }
  @media (prefers-reduced-motion: reduce) { .toast { animation: none; } }
</style>
