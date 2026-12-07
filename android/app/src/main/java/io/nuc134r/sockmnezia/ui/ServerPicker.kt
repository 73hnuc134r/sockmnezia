package io.nuc134r.sockmnezia.ui

import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectDragGesturesAfterLongPress
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowRight
import androidx.compose.material.icons.filled.Check
import androidx.compose.material3.Checkbox
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.zIndex
import io.nuc134r.sockmnezia.R
import io.nuc134r.sockmnezia.core.OwnServer
import io.nuc134r.sockmnezia.core.TestResult

/*
 * The server picker shared by the server list (pick one) and the group editor (pick several): servers grouped by
 * host in collapsible islands, the same rows everywhere. Picking several shows a checkbox on every row and the
 * number picked on each host header.
 */

/** Ping order: fastest first, failed and untested last. */
fun pingKey(r: TestResult?): Long = if (r?.ok == true) r.ms else Long.MAX_VALUE

/** Servers grouped by host (domain or IP): in the order hosts first appear, or by their fastest server; rows by
 * ping too when [byPing]. */
fun hostGroups(servers: List<OwnServer>, byPing: Boolean): List<Pair<String, List<OwnServer>>> {
    val g = servers.groupBy { it.address }.entries.map { (h, rows) -> h to if (byPing) rows.sortedBy { pingKey(it.last) } else rows }
    return if (byPing) g.sortedBy { (_, rows) -> rows.minOf { pingKey(it.last) } } else g
}

/**
 * One host: a header (icon, host, server count, country, chevron) that shows or hides its servers ([rows]).
 * [marked]: the host of the server in use (a check instead of the icon). [picked]: in multi-pick mode, how many of
 * its servers are picked (shown on the header, so a collapsed host still tells).
 */
@Composable
fun HostIsland(
    host: String,
    servers: List<OwnServer>,
    open: Boolean,
    onToggle: () -> Unit,
    modifier: Modifier = Modifier,
    marked: Boolean = false,
    picked: Int? = null,
    rows: @Composable ColumnScope.() -> Unit,
) {
    val cs = MaterialTheme.colorScheme
    val country = servers.firstOrNull()?.hostCountry.orEmpty()
    val highlight = marked || (picked ?: 0) > 0
    Island(modifier, compact = true) {
        Row(
            Modifier.fillMaxWidth().clip(RoundedCornerShape(20.dp)).clickable(onClick = onToggle)
                .padding(start = 6.dp, end = 6.dp, top = 4.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Box(
                Modifier.size(32.dp).clip(RoundedCornerShape(10.dp)).background(if (highlight) cs.primaryContainer else cs.surfaceContainerHigh),
                contentAlignment = Alignment.Center,
            ) {
                Icon(
                    if (highlight) Icons.Default.Check else DnsIcon, null, Modifier.size(18.dp),
                    tint = if (highlight) cs.onPrimaryContainer else cs.onSurfaceVariant,
                )
            }
            Column(Modifier.weight(1f).padding(horizontal = 10.dp)) {
                Text(host, style = MaterialTheme.typography.titleSmall, maxLines = 1, overflow = TextOverflow.Ellipsis)
                Text(
                    if (picked != null && picked > 0) stringResource(R.string.picked_of, picked, servers.size)
                    else pluralStringResource(R.plurals.servers_count, servers.size, servers.size),
                    style = MaterialTheme.typography.labelMedium,
                    color = if (picked != null && picked > 0) cs.primary else cs.onSurfaceVariant,
                )
            }
            CountryPing(country.takeIf { it.isNotBlank() }, null, text = countryName(country))
            val turn by animateFloatAsState(if (open) 90f else 0f, androidx.compose.animation.core.tween(IslandAnimMs), label = "chevron")
            Icon(
                Icons.AutoMirrored.Filled.KeyboardArrowRight,
                stringResource(if (open) R.string.collapse else R.string.expand),
                Modifier.padding(start = 4.dp).size(24.dp).rotate(turn),
                tint = cs.onSurfaceVariant,
            )
        }
        if (open) {
            Spacer(Modifier.height(4.dp))
            rows()
        }
    }
}

/** A server row in multi-pick mode: a checkbox, the name, its pills and the ping pill (tap to test). */
@Composable
fun PickRow(index: Int, count: Int, s: OwnServer, checked: Boolean, onToggle: () -> Unit, pill: @Composable () -> Unit) {
    GroupRow(index, count, selected = checked, onClick = onToggle, compact = true) {
        Checkbox(checked, null)
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(s.name, style = MaterialTheme.typography.bodyLarge, maxLines = 1, overflow = TextOverflow.Ellipsis)
            Row(verticalAlignment = Alignment.CenterVertically) {
                ServerTags(s.protocol, s.security, s.network, s.port, Modifier.weight(1f), onPrimary = checked)
                Box(Modifier.padding(start = 8.dp)) { pill() }
            }
        }
    }
}

/** Drag handle (Material "drag_handle"). */
val DragIcon by lazy { pathIcon("DragHandle", "M20,9H4v2h16V9zM4,15h16v-2H4v2z") }

/**
 * A flat list reordered by touching and holding a row, then dragging it (a plain swipe still scrolls the screen):
 * [item] gets the row's index and whether it is being dragged; [onMove] moves a key from one index to the next as the
 * row is dragged past its neighbour.
 */
@Composable
fun ReorderColumn(
    keys: List<String>,
    onMove: (from: Int, to: Int) -> Unit,
    modifier: Modifier = Modifier,
    item: @Composable (index: Int, key: String, dragging: Boolean) -> Unit,
) {
    val heights = remember { mutableStateMapOf<String, Int>() }
    var dragging by remember { mutableStateOf<String?>(null) }
    var offset by remember { mutableFloatStateOf(0f) }
    val current by rememberUpdatedState(keys)
    val move by rememberUpdatedState(onMove)
    val haptic = androidx.compose.ui.platform.LocalHapticFeedback.current
    Column(modifier, verticalArrangement = Arrangement.spacedBy(GroupGap)) {
        keys.forEachIndexed { i, k ->
            androidx.compose.runtime.key(k) {
                val isDragged = dragging == k
                val drag = Modifier.pointerInput(k) {
                    val gap = GroupGap.toPx()
                    detectDragGesturesAfterLongPress(
                        onDragStart = {
                            haptic.performHapticFeedback(androidx.compose.ui.hapticfeedback.HapticFeedbackType.LongPress)
                            dragging = k; offset = 0f
                        },
                        onDragEnd = { dragging = null; offset = 0f },
                        onDragCancel = { dragging = null; offset = 0f },
                    ) { change, d ->
                        change.consume()
                        offset += d.y
                        val list = current
                        val at = list.indexOf(k)
                        if (at < 0) return@detectDragGesturesAfterLongPress
                        val next = list.getOrNull(at + 1)
                        val prev = list.getOrNull(at - 1)
                        if (next != null && offset > (heights[next] ?: 0) / 2f) {
                            move(at, at + 1)
                            offset -= (heights[next] ?: 0) + gap
                        } else if (prev != null && offset < -(heights[prev] ?: 0) / 2f) {
                            move(at, at - 1)
                            offset += (heights[prev] ?: 0) + gap
                        }
                    }
                }
                Box(
                    Modifier.zIndex(if (isDragged) 1f else 0f)
                        .graphicsLayer { translationY = if (isDragged) offset else 0f; shadowElevation = if (isDragged) 8f else 0f }
                        .onGloballyPositioned { heights[k] = it.size.height }
                        .then(drag),
                ) { item(i, k, isDragged) }
            }
        }
    }
}
