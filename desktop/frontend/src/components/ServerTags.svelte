<script lang="ts">
  import Tag from "./Tag.svelte";
  import { t } from "../lib/i18n";
  // Protocol, security, transport (not tcp) and port as pills, the same as the Android app. Shadowsocks encrypts
  // by itself, so its "none" (no TLS around it) is not flagged red.
  let { protocol = "", security = "", network = "", port = 0 }: { protocol?: string; security?: string; network?: string; port?: number } = $props();
  const net = (n: string) => (n === "ws" || n === "grpc" || n === "xhttp" ? n.toUpperCase() : n);
</script>

<span class="tags">
  {#if protocol}<Tag text={protocol === "shadowsocks" ? "SS" : protocol.toUpperCase()} tone="tonal" />{/if}
  {#if security === "none" && protocol !== "shadowsocks"}<Tag text="NONE" tone="red" title="no TLS / Reality" />
  {:else if security && security !== "none"}<Tag text={security === "reality" ? "Reality" : security.toUpperCase()} tone="tonal" />{/if}
  {#if network && network !== "tcp" && network !== "raw"}<Tag text={net(network)} tone="tonal" />{/if}
  {#if protocol === "vless" && security === "reality" && (!network || network === "tcp" || network === "raw")}
    <Tag text="TCP" tone="amber" title={t("tcp_reality_hint")} />{/if}
  {#if port > 0}<Tag text={String(port)} />{/if}
</span>

<style>
  .tags { display: inline-flex; flex-wrap: wrap; gap: 4px; vertical-align: middle; }
</style>
