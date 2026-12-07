package io.nuc134r.sockmnezia.ui.screens

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Check
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Checkbox
import androidx.compose.material3.ExtendedFloatingActionButton
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.SegmentedButton
import androidx.compose.material3.SegmentedButtonDefaults
import androidx.compose.material3.SingleChoiceSegmentedButtonRow
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.nestedscroll.nestedScroll
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalResources
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.navigation.NavController
import io.nuc134r.sockmnezia.R
import io.nuc134r.sockmnezia.core.Core
import io.nuc134r.sockmnezia.core.Group
import io.nuc134r.sockmnezia.core.GroupStrategy
import io.nuc134r.sockmnezia.ui.GroupRow
import io.nuc134r.sockmnezia.ui.GroupShareSheet
import io.nuc134r.sockmnezia.ui.Hint
import io.nuc134r.sockmnezia.ui.Island
import io.nuc134r.sockmnezia.ui.LocalSnackbar
import io.nuc134r.sockmnezia.ui.Routes
import io.nuc134r.sockmnezia.ui.Section
import io.nuc134r.sockmnezia.ui.ServerTags
import io.nuc134r.sockmnezia.ui.PingPill
import io.nuc134r.sockmnezia.ui.DragIcon
import io.nuc134r.sockmnezia.ui.HostIsland
import io.nuc134r.sockmnezia.ui.PickRow
import io.nuc134r.sockmnezia.ui.ReorderColumn
import io.nuc134r.sockmnezia.ui.hostGroups
import kotlinx.coroutines.withTimeoutOrNull
import kotlinx.coroutines.launch
import io.nuc134r.sockmnezia.ui.TipRow
import io.nuc134r.sockmnezia.ui.act
import io.nuc134r.sockmnezia.ui.rememberFabVisibility

/** Most servers in one group (xrayconf.MaxGroup). */
private const val MaxGroup = 8

/** Builds or edits a server group (D46): a name, how a live server is chosen, and 2–8 of the own servers. */
@Composable
fun GroupEditScreen(nav: NavController, id: String) {
    val ctx = LocalContext.current
    val res = LocalResources.current
    val scope = rememberCoroutineScope()
    val snackbar = LocalSnackbar.current
    val revision by Core.revision.collectAsState()
    val isNew = id == Routes.NEW

    var loaded by rememberSaveable { mutableStateOf(isNew) }
    var name by rememberSaveable { mutableStateOf("") }
    var strategy by rememberSaveable { mutableStateOf(GroupStrategy.FASTEST) }
    var members by rememberSaveable { mutableStateOf(listOf<String>()) }
    var servers by remember { mutableStateOf(Core.lastServers) }
    /** Servers being tested from this screen. */
    val testing = remember { androidx.compose.runtime.mutableStateMapOf<String, Boolean>() }
    var usedIn by remember { mutableStateOf(emptyList<String>()) }
    /** Hosts shown open; all collapsed at first. */
    val expanded = remember { androidx.compose.runtime.mutableStateMapOf<String, Boolean>() }
    var active by remember { mutableStateOf(false) }
    var deleting by remember { mutableStateOf(false) }
    var sharing by remember { mutableStateOf(false) }

    LaunchedEffect(revision) { runCatching { servers = Core.ownServers() } }
    LaunchedEffect(id, revision) {
        runCatching { Core.groups().firstOrNull { it.id == id } }.getOrNull()?.let { g ->
            if (!loaded) {
                name = g.name
                strategy = g.strategy
                members = g.members.mapNotNull { it.server }
                loaded = true
            }
            usedIn = g.usedIn
            active = g.active
        }
    }
    val valid = loaded && members.size in 2..MaxGroup

    val fabsShown = rememberFabVisibility()
    Box(Modifier.fillMaxSize().nestedScroll(fabsShown.connection)) {
        Column(Modifier.verticalScroll(rememberScrollState()).padding(top = 8.dp, bottom = 96.dp)) {
            Section {
                OutlinedTextField(
                    name, { name = it }, label = { Text(stringResource(R.string.chain_name)) },
                    placeholder = { Text(stringResource(R.string.group_name_hint)) }, singleLine = true, modifier = Modifier.fillMaxWidth(),
                )
                Text(stringResource(R.string.group_strategy))
                val strategies = listOf(
                    GroupStrategy.FASTEST to R.string.group_fastest, GroupStrategy.ANY to R.string.group_any,
                    GroupStrategy.PRIORITY to R.string.group_priority,
                )
                SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth()) {
                    strategies.forEachIndexed { i, (v, label) ->
                        SegmentedButton(selected = strategy == v, onClick = { strategy = v }, shape = SegmentedButtonDefaults.itemShape(i, strategies.size)) {
                            Text(stringResource(label), maxLines = 1)
                        }
                    }
                }
                Hint(stringResource(when (strategy) {
                    GroupStrategy.ANY -> R.string.group_any_hint
                    GroupStrategy.PRIORITY -> R.string.group_priority_hint
                    else -> R.string.group_fastest_hint
                }))
            }
            fun toggle(sid: String) {
                members = if (sid in members) members - sid else if (members.size < MaxGroup) members + sid else members
            }
            fun testOne(sid: String) {
                if (testing[sid] == true) return
                testing[sid] = true
                scope.launch {
                    withTimeoutOrNull(25_000L) { runCatching { Core.testSaved(serverId = sid) } }
                    testing.remove(sid)
                    runCatching { servers = Core.ownServers() }
                }
            }
            // Priority: the picked servers in order, reordered by touch-and-hold then drag (no grouping: the order is the point).
            if (strategy == GroupStrategy.PRIORITY && members.isNotEmpty()) {
                Island(title = stringResource(R.string.group_order)) {
                    Hint(stringResource(R.string.group_order_hint_touch), modifier = Modifier.padding(horizontal = 8.dp))
                    ReorderColumn(members, onMove = { from, to ->
                        members = members.toMutableList().apply { add(to, removeAt(from)) }
                    }) { i, sid, dragging ->
                        val s = servers.firstOrNull { it.id == sid }
                        GroupRow(i, members.size, selected = dragging, compact = true) {
                            Text("${i + 1}", style = MaterialTheme.typography.titleMedium, color = MaterialTheme.colorScheme.primary)
                            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                                Text(s?.name ?: sid, style = MaterialTheme.typography.bodyLarge, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                if (s != null) ServerTags(s.protocol, s.security, s.network, s.port)
                            }
                            if (s != null) PingPill(s.last, testing[sid] == true) { testOne(sid) }
                            Icon(DragIcon, stringResource(R.string.group_drag_hold), Modifier.size(40.dp).padding(8.dp), tint = MaterialTheme.colorScheme.onSurfaceVariant)
                        }
                    }
                }
            }
            // The servers to pick from: the same host islands as the server list, with checkboxes.
            Section(stringResource(R.string.group_members, members.size, MaxGroup)) {
                if (servers.size < 2) TipRow(stringResource(R.string.group_need_servers))
            }
            hostGroups(servers, byPing = false).forEach { (host, rows) ->
                val open = expanded[host] == true
                HostIsland(host, rows, open, onToggle = { expanded[host] = !open }, picked = rows.count { it.id in members }) {
                    rows.forEachIndexed { i, s ->
                        val on = s.id in members
                        PickRow(i, rows.size, s, on, onToggle = { toggle(s.id) }) {
                            PingPill(s.last, testing[s.id] == true, onPrimary = on) { testOne(s.id) }
                        }
                    }
                }
            }
            Section { TipRow(stringResource(R.string.group_fail_closed)) }
            if (!isNew) {
                FlowRow(
                    Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 4.dp),
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                ) {
                    if (!active) {
                        FilledTonalButton(enabled = valid, onClick = {
                            scope.act(ctx, snackbar) {
                                Core.saveGroup(Group(id, name, members, strategy))
                                Core.setActiveGroup(id)
                                nav.popBackStack()
                            }
                        }) { Text(stringResource(R.string.group_use), maxLines = 1) }
                    }
                    OutlinedButton(onClick = { sharing = true }) { Text(stringResource(R.string.share)) }
                    TextButton(onClick = { deleting = true }) { Text(stringResource(R.string.delete), color = MaterialTheme.colorScheme.error) }
                }
                if (usedIn.isNotEmpty()) Hint(stringResource(R.string.group_used_in, usedIn.joinToString(", ")), modifier = Modifier.padding(horizontal = 24.dp))
            }
        }
        AnimatedVisibility(
            fabsShown.visible,
            enter = slideInVertically { it } + fadeIn(),
            exit = slideOutVertically { it } + fadeOut(),
            modifier = Modifier.align(Alignment.BottomEnd),
        ) {
            ExtendedFloatingActionButton(
                onClick = {
                    if (valid) scope.act(ctx, snackbar, ok = res.getString(R.string.group_saved)) {
                        Core.saveGroup(Group(if (isNew) null else id, name, members, strategy))
                        nav.popBackStack()
                    }
                },
                icon = { Icon(Icons.Default.Check, null) },
                text = { Text(stringResource(R.string.save)) },
                containerColor = if (valid) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.surfaceContainerHighest,
                contentColor = if (valid) MaterialTheme.colorScheme.onPrimary else MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.padding(16.dp),
            )
        }
    }

    if (sharing) GroupShareSheet(id, name, onDismiss = { sharing = false })
    if (deleting) {
        AlertDialog(
            onDismissRequest = { deleting = false },
            title = { Text(stringResource(R.string.group_delete_q, name)) },
            confirmButton = {
                TextButton(onClick = {
                    deleting = false
                    scope.act(ctx, snackbar) {
                        Core.deleteGroup(id)
                        nav.popBackStack()
                    }
                }) { Text(stringResource(R.string.delete)) }
            },
            dismissButton = { TextButton(onClick = { deleting = false }) { Text(stringResource(R.string.cancel)) } },
        )
    }
}
