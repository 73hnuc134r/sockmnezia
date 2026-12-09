package io.nuc134r.sockmnezia.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import kotlinx.coroutines.launch
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Icon
import androidx.compose.material.icons.filled.Check
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import io.nuc134r.sockmnezia.R
import io.nuc134r.sockmnezia.core.HopInfo

/** A hop's number in a filled circle: own servers in the secondary container, Amnezia ("A") in the tertiary. */
@Composable
fun HopDot(amnezia: Boolean, label: String, modifier: Modifier = Modifier) {
    val cs = MaterialTheme.colorScheme
    Box(
        modifier.size(32.dp).clip(CircleShape).background(if (amnezia) cs.tertiaryContainer else cs.secondaryContainer),
        contentAlignment = Alignment.Center,
    ) {
        Text(label, color = if (amnezia) cs.onTertiaryContainer else cs.onSecondaryContainer, fontSize = 13.sp, fontWeight = FontWeight.SemiBold)
    }
}

/** The hop's name, or "deleted server" when it no longer exists. */
@Composable
fun hopName(h: HopInfo): String = if (h.missing) stringResource(R.string.hop_missing) else h.name

/** What is known about one hop for display: its country and last ping. */
data class HopState(
    val country: String? = null,
    val ms: Long? = null,
    val failed: Boolean = false,
    /** Connected, then a bigger download stopped (D57): shown apart from a failure. */
    val stalled: Boolean = false,
    /** The last test's exit IP (long press on the pill), and how to test the hop again (tap); null: none. */
    val ip: String? = null,
    val onTest: (() -> Unit)? = null,
    val testing: Boolean = false,
)

/** The hops top to bottom as a numbered rail: number, name, country+ping, then the pills (D43). Amnezia is "A". */
@Composable
fun ChainStepper(hops: List<HopInfo>, modifier: Modifier = Modifier, state: (Int) -> HopState = { HopState() }) {
    val cs = MaterialTheme.colorScheme
    Column(modifier.fillMaxWidth()) {
        hops.forEachIndexed { i, h ->
            if (i > 0) Box(Modifier.padding(start = 15.dp, top = 4.dp, bottom = 4.dp).width(2.dp).height(14.dp).background(cs.outlineVariant))
            val st = state(i)
            Row(verticalAlignment = Alignment.Top) {
                // A single server needs no number.
                if (hops.size > 1) Box(
                    Modifier.padding(top = 2.dp).size(32.dp).clip(CircleShape)
                        .background(if (h.isAmnezia) cs.tertiaryContainer else cs.secondaryContainer),
                    contentAlignment = Alignment.Center,
                ) {
                    Text(
                        if (h.isAmnezia) "A" else "${i + 1}", fontSize = 13.sp, fontWeight = FontWeight.SemiBold,
                        color = if (h.isAmnezia) cs.onTertiaryContainer else cs.onSecondaryContainer,
                    )
                }
                Column(Modifier.weight(1f).padding(start = if (hops.size > 1) 14.dp else 0.dp), verticalArrangement = androidx.compose.foundation.layout.Arrangement.spacedBy(6.dp)) {
                    // The name gets the whole width; country and ping sit at the end of the pill row.
                    Text(
                        hopName(h), style = MaterialTheme.typography.bodyLarge, maxLines = 1,
                        overflow = androidx.compose.ui.text.style.TextOverflow.Ellipsis,
                    )
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        HopTags(h, Modifier.weight(1f))
                        CountryPing(
                            st.country ?: h.country.takeIf { it.isNotBlank() }, st.ms ?: h.inUseMs.takeIf { it > 0 },
                            failed = st.failed && !st.testing,
                            stalled = st.stalled && !st.testing,
                            text = if (st.testing) stringResource(R.string.conn_testing) else null,
                            modifier = Modifier.padding(start = 6.dp).pingGestures(
                                st.ip, enabled = !st.testing, onTest = st.onTest,
                                note = if (st.stalled) stringResource(R.string.err_stalled) else null,
                            ),
                        )
                    }
                    // A running group: the server new connections use ("Fastest") and how many answer (D50).
                    if (h.isGroup && h.running) GroupRunning(h)
                }
            }
        }
    }
}

/** "In use: Frankfurt · 2 of 3 answer" under a running group hop; a warning while none answers. */
@Composable
private fun GroupRunning(h: HopInfo) {
    val cs = MaterialTheme.colorScheme
    if (h.live == 0) {
        Text(stringResource(R.string.group_none_live), style = MaterialTheme.typography.bodySmall, color = cs.error)
        return
    }
    val live = stringResource(R.string.group_live, h.live, h.members.size)
    Row(verticalAlignment = Alignment.CenterVertically) {
        h.inUse?.let {
            Icon(androidx.compose.material.icons.Icons.Default.Check, null, Modifier.size(16.dp), tint = cs.primary)
            Text(
                stringResource(R.string.group_in_use, it), style = MaterialTheme.typography.bodyMedium, color = cs.primary,
                maxLines = 1, overflow = androidx.compose.ui.text.style.TextOverflow.Ellipsis,
                modifier = Modifier.padding(start = 4.dp).weight(1f, fill = false),
            )
            Text(" · ", style = MaterialTheme.typography.bodySmall, color = cs.onSurfaceVariant)
        }
        Text(live, style = MaterialTheme.typography.bodySmall, color = cs.onSurfaceVariant, maxLines = 1)
    }
}

/** A tiny tag: 10sp text in a tinted rounded box, as small as stays readable. */
@Composable
fun Tag(text: String, color: Color, modifier: Modifier = Modifier) {
    Text(
        text,
        modifier = modifier
            .background(color.copy(alpha = 0.16f), androidx.compose.foundation.shape.RoundedCornerShape(4.dp))
            .padding(horizontal = 4.dp),
        color = color, fontSize = 10.sp, lineHeight = 14.sp, fontWeight = FontWeight.Medium, maxLines = 1,
    )
}

/** Protocol, security, transport and port as pills ("ss" for shadowsocks to keep it short; the port without ":").
 * No encryption is shown in the error colours so it stands out (not for Shadowsocks, which has its own). */
@Composable
fun ServerTags(protocol: String, security: String, network: String, port: Int, modifier: Modifier = Modifier, onPrimary: Boolean = false) {
    val cs = MaterialTheme.colorScheme
    val tonal = if (onPrimary) cs.onPrimaryContainer.copy(alpha = 0.14f) else cs.secondaryContainer
    val onTonal = if (onPrimary) cs.onPrimaryContainer else cs.onSecondaryContainer
    val (neutral, onNeutral) = neutralPill(onPrimary)
    // Wraps to a second line rather than cutting the last pills off when the row is narrow.
    androidx.compose.foundation.layout.FlowRow(
        modifier,
        horizontalArrangement = androidx.compose.foundation.layout.Arrangement.spacedBy(4.dp),
        verticalArrangement = androidx.compose.foundation.layout.Arrangement.spacedBy(4.dp),
    ) {
        if (protocol.isNotBlank()) Pill(protocolLabel(protocol), tonal, onTonal)
        when {
            security == "reality" || security == "tls" -> Pill(securityLabel(security), tonal, onTonal)
            // Shadowsocks encrypts by itself: its "none" means no TLS around it, not plain text.
            security.isNotBlank() && protocol != "shadowsocks" -> Pill(security, cs.errorContainer, cs.onErrorContainer)
        }
        if (network.isNotBlank() && network != "tcp" && network != "raw") Pill(networkLabel(network), tonal, onTonal)
        if (rawTcpReality(protocol, security, network)) TcpPill()
        if (port > 0) Pill("$port", neutral, onNeutral)
    }
}

fun protocolLabel(p: String) = when (p) {
    "vless" -> "VLESS"; "vmess" -> "VMess"; "trojan" -> "Trojan"; "shadowsocks" -> "SS"; "socks" -> "SOCKS"; "http" -> "HTTP"
    else -> p
}

fun securityLabel(s: String) = when (s) { "reality" -> "Reality"; "tls" -> "TLS"; else -> s }

fun networkLabel(n: String) = when (n) {
    "ws" -> "WS"; "grpc" -> "gRPC"; "xhttp" -> "XHTTP"; "httpupgrade" -> "HTTPUpgrade"; "kcp" -> "mKCP"; "h2", "http" -> "H2"
    else -> n
}

/** Pills for a hop: "amnezia" for Amnezia, otherwise the server's protocol, security, transport and port. */
@Composable
fun HopTags(h: HopInfo, modifier: Modifier = Modifier, withPort: Boolean = true, onPrimary: Boolean = false) {
    if (h.isGroup) {
        GroupTags(h.members.size, h.strategy, modifier, onPrimary)
    } else if (h.isAmnezia) {
        Pill("amnezia", MaterialTheme.colorScheme.tertiaryContainer, MaterialTheme.colorScheme.onTertiaryContainer, modifier)
    } else if (!h.missing) {
        ServerTags(h.protocol, h.security, h.network, if (withPort) h.port else 0, modifier, onPrimary)
    }
}

/** VLESS + Reality over plain TCP: reported throttled in Russia since early 2026 (D45). */
fun rawTcpReality(protocol: String, security: String, network: String) =
    protocol == "vless" && security == "reality" && (network.isBlank() || network == "tcp" || network == "raw")

/** An amber "TCP" pill; tapping it says why. */
@Composable
private fun TcpPill() {
    val levels = io.nuc134r.sockmnezia.ui.theme.LocalLevels.current
    val snackbar = LocalSnackbar.current
    val scope = androidx.compose.runtime.rememberCoroutineScope()
    val text = stringResource(R.string.tcp_reality_hint)
    Pill(
        "TCP", levels.warn, levels.onWarn,
        Modifier.clip(androidx.compose.foundation.shape.RoundedCornerShape(6.dp)).clickable {
            scope.launch { snackbar.showSnackbar(text, withDismissAction = true) }
        },
    )
}

/** A group's pills (D46): its size and how it picks a server. */
@Composable
fun GroupTags(size: Int, strategy: String, modifier: Modifier = Modifier, onPrimary: Boolean = false) {
    val cs = MaterialTheme.colorScheme
    val (bg, fg) = if (onPrimary) cs.onPrimaryContainer.copy(alpha = 0.14f) to cs.onPrimaryContainer else cs.tertiaryContainer to cs.onTertiaryContainer
    val (nbg, nfg) = neutralPill(onPrimary)
    Row(modifier, horizontalArrangement = androidx.compose.foundation.layout.Arrangement.spacedBy(4.dp)) {
        Pill(androidx.compose.ui.res.pluralStringResource(R.plurals.servers_count, size, size), bg, fg)
        Pill(stringResource(when (strategy) {
            io.nuc134r.sockmnezia.core.GroupStrategy.ANY -> R.string.group_any
            io.nuc134r.sockmnezia.core.GroupStrategy.PRIORITY -> R.string.group_priority
            else -> R.string.group_fastest
        }), nbg, nfg)
    }
}
