package io.nuc134r.sockmnezia.ui

import androidx.compose.foundation.background
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.foundation.layout.height
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowRight
import androidx.compose.ui.draw.rotate
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.MoreVert
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.ui.input.nestedscroll.nestedScroll
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.Share
import androidx.compose.material3.ExtendedFloatingActionButton
import androidx.compose.material3.CircularProgressIndicator
import kotlinx.coroutines.withTimeoutOrNull
import androidx.compose.material3.FloatingActionButton
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.FilterChip
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.RadioButton
import androidx.compose.material3.SwipeToDismissBox
import androidx.compose.material3.SwipeToDismissBoxValue
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberSwipeToDismissBoxState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.navigation.NavController
import io.nuc134r.sockmnezia.AppPrefs
import io.nuc134r.sockmnezia.R
import io.nuc134r.sockmnezia.core.ChainInfo
import io.nuc134r.sockmnezia.core.Core
import io.nuc134r.sockmnezia.core.CoreError
import io.nuc134r.sockmnezia.core.OwnServer
import io.nuc134r.sockmnezia.core.GroupInfo
import io.nuc134r.sockmnezia.core.TestResult
import io.nuc134r.sockmnezia.ui.screens.AddServerDialog
import io.nuc134r.sockmnezia.ui.screens.PickedHop
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Semaphore
import kotlinx.coroutines.sync.withPermit

/** One entry of a row's ⋮ menu. */
private class MenuAction(val label: String, val onClick: () -> Unit)

/** One from each list in turn: [[a1, a2], [b1]] -> [a1, b1, a2]. */
private fun <T> interleave(lists: List<List<T>>): List<T> {
    val out = ArrayList<T>()
    var i = 0
    while (lists.any { i < it.size }) {
        lists.forEach { if (i < it.size) out += it[i] }
        i++
    }
    return out
}

/** Tests run at once by "Test all" (each starts a temporary Xray instance). */
private const val TestConcurrency = 4

/** A row shows "testing" at most this long (the core gives up after 20 s). */
private const val TestUiTimeoutMs = 25_000L

/**
 * Screen: what the proxy connects through. Saved chains and, in a separate list grouped by host, single
 * servers, plus creating a chain, adding a server or importing links. Tapping a row selects it and goes back.
 * The ping pill shows the last Test (kept by the core) and runs one when tapped; swiping a row right tests it,
 * left deletes it (after a confirmation). Tests run in a temporary instance and never touch the running proxy.
 */
/**
 * The same screen as a hop picker for the chain editor ([pickHop] = Amnezia's state there: "ready", "used" or
 * "setup"): no chains, Amnezia as its own row at the top, and tapping a row hands the hop back to the editor
 * (through its saved state) instead of selecting it.
 */
@Composable
fun SelectScreen(nav: NavController, pickHop: String? = null) {
    val picking = pickHop != null
    val onDone: () -> Unit = { nav.popBackStack() }
    fun pick(v: String) {
        nav.previousBackStackEntry?.savedStateHandle?.set(PickedHop, v)
        nav.popBackStack()
    }
    val ctx = LocalContext.current
    val scope = rememberCoroutineScope()
    val snackbar = LocalSnackbar.current
    val prefs = remember { AppPrefs(ctx) }
    val revision by Core.revision.collectAsState()
    var reload by remember { mutableIntStateOf(0) }
    var chains by remember { mutableStateOf(Core.lastChains) }
    var servers by remember { mutableStateOf(Core.lastServers) }
    var deleteChain by remember { mutableStateOf<ChainInfo?>(null) }
    var deleteServer by remember { mutableStateOf<OwnServer?>(null) }
    var shareChain by remember { mutableStateOf<ChainInfo?>(null) }
    var shareServer by remember { mutableStateOf<OwnServer?>(null) }
    var groups by remember { mutableStateOf(Core.lastGroups) }
    var deleteGroup by remember { mutableStateOf<GroupInfo?>(null) }
    var shareGroup by remember { mutableStateOf<GroupInfo?>(null) }
    var shareAll by remember { mutableStateOf(false) }
    var adding by remember { mutableStateOf(false) }
    var sort by remember { mutableStateOf(prefs.listSort) }
    /** Tests in flight; finished results come from the core with the lists. */
    val running = remember { mutableStateMapOf<String, Boolean>() }
    var testingAll by remember { mutableStateOf(false) }
    LaunchedEffect(revision, reload) {
        runCatching { chains = Core.chains() }
        runCatching { servers = Core.ownServers() }
        runCatching { groups = Core.groups() }
    }
    /** Runs one test, at most once at a time per row. The row stops showing "testing" after [TestUiTimeoutMs] even
     * if the core is still busy, so a stuck test can never block the row or Test all. */
    suspend fun test(key: String, block: suspend () -> Unit) {
        if (running[key] == true) return
        running[key] = true
        val job = scope.async { runCatching { block() } }
        withTimeoutOrNull(TestUiTimeoutMs) { job.await() }
        running.remove(key)
        reload++
    }
    fun testChain(c: ChainInfo) = scope.launch { test("c:${c.id}") { Core.testSaved(chainId = c.id) } }
    fun testServer(s: OwnServer) = scope.launch { test("s:${s.id}") { Core.testSaved(serverId = s.id) } }
    fun testGroup(g: GroupInfo) = scope.launch { test("g:${g.id}") { Core.testSaved(chainId = Core.groupRef(g.id)) } }
    fun testAll() = scope.launch {
        if (testingAll) return@launch
        testingAll = true
        // Start from a clean list: old pings must not sit next to new ones.
        runCatching { Core.clearTests() }
        runCatching { chains = Core.chains() }
        runCatching { servers = Core.ownServers() }
        // Interleaved by entry host, so tests running at once go to different servers: several TLS handshakes
        // to one server name in a burst can make DPI freeze it (D45; the core also gives each host one test at
        // a time).
        val addrOf = servers.associate { it.id to it.address }
        val jobs = (if (picking) emptyList() else chains).map { c ->
            (c.hops.firstOrNull()?.let { h -> if (h.isAmnezia) "amnezia" else addrOf[h.server] } ?: "") to
                suspend { test("c:${c.id}") { Core.testSaved(chainId = c.id) } }
        } + groups.map { g ->
            (addrOf[g.members.firstOrNull()?.server] ?: "") to suspend { test("g:${g.id}") { Core.testSaved(chainId = Core.groupRef(g.id)) } }
        } + servers.map { s -> s.address to suspend { test("s:${s.id}") { Core.testSaved(serverId = s.id) } } }
        val sem = Semaphore(TestConcurrency)
        interleave(jobs.groupBy({ it.first }, { it.second }).values.toList())
            .map { t -> async { sem.withPermit { t() } } }.awaitAll()
        testingAll = false
    }
    /** Ping order: fastest first, failed and untested last. */
    fun pingKey(r: TestResult?): Long = if (r?.ok == true) r.ms else Long.MAX_VALUE
    val labelTest = stringResource(R.string.test)
    val labelEdit = stringResource(R.string.chain_edit)
    val labelShare = stringResource(R.string.share)
    val labelDelete = stringResource(R.string.delete)

    val hostCountryOf = servers.associate { it.id to it.hostCountry }
    var addMenu by remember { mutableStateOf(false) }
    /** Hosts whose servers are shown; all are collapsed at first. */
    val expanded = remember { mutableStateMapOf<String, Boolean>() }

    val fabsShown = rememberFabVisibility()
    Box(Modifier.fillMaxSize().nestedScroll(fabsShown.connection)) {
    LazyColumn(Modifier.fillMaxSize(), contentPadding = PaddingValues(bottom = 96.dp)) {
        item(key = "top") {
            Row(Modifier.fillMaxWidth().padding(start = 16.dp, end = 8.dp, bottom = 4.dp), verticalAlignment = Alignment.CenterVertically) {
                listOf("name" to R.string.sort_name, "ping" to R.string.sort_ping).forEach { (k, label) ->
                    FilterChip(
                        selected = sort == k, onClick = { sort = k; prefs.listSort = k },
                        label = { Text(stringResource(label)) }, modifier = Modifier.padding(end = 8.dp),
                    )
                }
                Spacer(Modifier.weight(1f))
                if (!picking && (servers.isNotEmpty() || chains.isNotEmpty())) {
                    IconButton(onClick = { shareAll = true }) { Icon(Icons.Default.Share, stringResource(R.string.share_all)) }
                }
            }
        }

        if (pickHop != null) {
            item(key = "amnezia") { Island(Modifier.animateItem(), title = "Amnezia") { AmneziaPickRow(pickHop) { pick("amnezia") } } }
        } else if (chains.isNotEmpty()) {
            val shownChains = if (sort == "ping") chains.sortedBy { pingKey(it.last) } else chains
            item(key = "chains") {
                Island(Modifier.animateItem(), compact = true, title = stringResource(R.string.selector_chains), trailing = {
                    Text("${chains.size}", style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                }) {
                    shownChains.forEachIndexed { i, c ->
                        androidx.compose.runtime.key(c.id) {
                            SwipeRow(groupShape(i, shownChains.size), onTest = { testChain(c) }, onDelete = { deleteChain = c }) {
                                ListRow(
                                    i, shownChains.size, selected = c.active, title = c.name,
                                    onClick = {
                                        scope.act(ctx, snackbar) { Core.setActiveChain(c.id) }
                                        onDone()
                                    },
                                    menu = listOf(
                                        MenuAction(labelTest) { testChain(c) },
                                        MenuAction(labelEdit) { nav.navigate(Routes.chain(c.id)) },
                                        MenuAction(labelShare) { shareChain = c },
                                        MenuAction(labelDelete) { deleteChain = c },
                                    ),
                                    details = { ChainPath(c, hostCountryOf, onPrimary = c.active, modifier = it) },
                                    pill = { PingPill(c.last, running["c:${c.id}"] == true, onPrimary = c.active) { testChain(c) } },
                                    warning = if (c.error != null) stringResource(R.string.chain_cannot_run) else null,
                                )
                            }
                        }
                    }
                }
            }
        }

        if (groups.isNotEmpty()) {
            item(key = "groups") {
                Island(Modifier.animateItem(), compact = true, title = stringResource(R.string.selector_groups), trailing = {
                    Text("${groups.size}", style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                }) {
                    groups.forEachIndexed { i, g ->
                        androidx.compose.runtime.key(g.id) {
                            val selected = !picking && g.active
                            SwipeRow(groupShape(i, groups.size), onTest = { testGroup(g) }, onDelete = { deleteGroup = g }) {
                                ListRow(
                                    i, groups.size, selected = selected, title = g.name,
                                    onClick = {
                                        if (picking) {
                                            pick("group:${g.id}")
                                        } else {
                                            scope.act(ctx, snackbar) { Core.setActiveGroup(g.id) }
                                            onDone()
                                        }
                                    },
                                    menu = listOf(
                                        MenuAction(labelTest) { testGroup(g) },
                                        MenuAction(labelEdit) { nav.navigate(Routes.group(g.id)) },
                                        MenuAction(labelShare) { shareGroup = g },
                                        MenuAction(labelDelete) { deleteGroup = g },
                                    ),
                                    details = { m ->
                                        Column(m, verticalArrangement = Arrangement.spacedBy(4.dp)) {
                                            GroupTags(g.members.size, g.strategy, onPrimary = selected)
                                            Text(
                                                g.members.joinToString(" · ") { it.name }, fontSize = 12.sp, maxLines = 2, overflow = TextOverflow.Ellipsis,
                                                color = if (selected) MaterialTheme.colorScheme.onPrimaryContainer.copy(alpha = 0.8f) else MaterialTheme.colorScheme.onSurfaceVariant,
                                            )
                                        }
                                    },
                                    pill = { PingPill(g.last, running["g:${g.id}"] == true, onPrimary = selected) { testGroup(g) } },
                                )
                            }
                        }
                    }
                }
            }
        }

        if (servers.isEmpty()) {
            item(key = "empty") { Island(Modifier.animateItem()) { TipRow(stringResource(R.string.selector_no_servers)) } }
        }
        // One island per host (domain or IP): in the order hosts first appear, or by their fastest server.
        val groups = servers.groupBy { it.address }.entries.toList().let { g ->
            if (sort == "ping") g.sortedBy { e -> e.value.minOf { pingKey(it.last) } } else g
        }
        items(groups, key = { "host:" + it.key }) { (host, group) ->
            val rows = if (sort == "ping") group.sortedBy { pingKey(it.last) } else group
            val country = group.first().hostCountry
            val open = expanded[host] == true
            val hasActive = !picking && group.any { it.active }
            Island(Modifier.animateItem(), compact = true) {
                // The host header: tap to show or hide its servers (all hidden at first). A check marks the host of
                // the server in use while it is hidden.
                Row(
                    Modifier.fillMaxWidth().clip(RoundedCornerShape(20.dp)).clickable { expanded[host] = !open }
                        .padding(start = 6.dp, end = 6.dp, top = 4.dp, bottom = 4.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Box(
                        Modifier.size(32.dp).clip(RoundedCornerShape(10.dp)).background(
                            if (hasActive) MaterialTheme.colorScheme.primaryContainer else MaterialTheme.colorScheme.surfaceContainerHigh,
                        ),
                        contentAlignment = Alignment.Center,
                    ) {
                        Icon(
                            if (hasActive) Icons.Default.Check else DnsIcon, null, Modifier.size(18.dp),
                            tint = if (hasActive) MaterialTheme.colorScheme.onPrimaryContainer else MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                    Column(Modifier.weight(1f).padding(horizontal = 10.dp)) {
                        Text(host, style = MaterialTheme.typography.titleSmall, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        Text(
                            pluralStringResource(R.plurals.servers_count, group.size, group.size),
                            style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                    CountryPing(country.takeIf { it.isNotBlank() }, null, text = countryName(country))
                    val turn by animateFloatAsState(if (open) 90f else 0f, label = "chevron")
                    Icon(
                        Icons.AutoMirrored.Filled.KeyboardArrowRight,
                        stringResource(if (open) R.string.collapse else R.string.expand),
                        Modifier.padding(start = 4.dp).size(24.dp).rotate(turn),
                        tint = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
                if (open) {
                    Spacer(Modifier.height(4.dp))
                    rows.forEachIndexed { i, sv ->
                        androidx.compose.runtime.key(sv.id) {
                            val selected = !picking && sv.active
                            SwipeRow(groupShape(i, rows.size), onTest = { testServer(sv) }, onDelete = { deleteServer = sv }) {
                                ListRow(
                                    i, rows.size, selected = selected, title = sv.name,
                                    onClick = {
                                        if (picking) {
                                            pick("server:${sv.id}")
                                        } else {
                                            scope.act(ctx, snackbar) { Core.setActiveServer(sv.id) }
                                            onDone()
                                        }
                                    },
                                    menu = listOf(
                                        MenuAction(labelTest) { testServer(sv) },
                                        MenuAction(labelEdit) { nav.navigate(Routes.server(sv.id)) },
                                        MenuAction(labelShare) { shareServer = sv },
                                        MenuAction(labelDelete) { deleteServer = sv },
                                    ),
                                    details = { ServerTags(sv.protocol, sv.security, sv.network, sv.port, it, onPrimary = selected) },
                                    pill = { PingPill(sv.last, running["s:${sv.id}"] == true, onPrimary = selected) { testServer(sv) } },
                                )
                            }
                        }
                    }
                }
            }
        }
    }

    // Thumb actions at the bottom right (D43): test everything, add. Out of the way while scrolling down.
    AnimatedVisibility(
        fabsShown.visible,
        enter = slideInVertically { it } + fadeIn(),
        exit = slideOutVertically { it } + fadeOut(),
        modifier = Modifier.align(Alignment.BottomEnd),
    ) {
    Row(
        Modifier.padding(16.dp),
        horizontalArrangement = Arrangement.spacedBy(12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        FloatingActionButton(
            onClick = { testAll() },
            containerColor = MaterialTheme.colorScheme.secondaryContainer,
            contentColor = MaterialTheme.colorScheme.onSecondaryContainer,
        ) {
            if (testingAll) CircularProgressIndicator(Modifier.size(22.dp), strokeWidth = 2.5.dp, color = MaterialTheme.colorScheme.onSecondaryContainer)
            else Icon(Icons.Default.Refresh, stringResource(R.string.test_all))
        }
        Box {
            ExtendedFloatingActionButton(
                onClick = { addMenu = true },
                icon = { Icon(Icons.Default.Add, null) },
                text = { Text(stringResource(R.string.add)) },
            )
            DropdownMenu(addMenu, onDismissRequest = { addMenu = false }) {
                if (!picking) DropdownMenuItem(text = { Text(stringResource(R.string.chain_new)) }, onClick = {
                    addMenu = false; nav.navigate(Routes.chain(Routes.NEW))
                })
                if (!picking && servers.size >= 2) DropdownMenuItem(text = { Text(stringResource(R.string.group_new)) }, onClick = {
                    addMenu = false; nav.navigate(Routes.group(Routes.NEW))
                })
                DropdownMenuItem(text = { Text(stringResource(R.string.add_server)) }, onClick = {
                    addMenu = false; nav.navigate(Routes.server(Routes.NEW))
                })
                DropdownMenuItem(text = { Text(stringResource(R.string.import_links)) }, onClick = { addMenu = false; adding = true })
            }
        }
    }
    }
    }

    deleteChain?.let { c ->
        ConfirmDelete(stringResource(R.string.chain_delete_q, c.name), onDismiss = { deleteChain = null }) {
            scope.act(ctx, snackbar) { Core.deleteChain(c.id) }
        }
    }
    deleteServer?.let { s ->
        ConfirmDelete(stringResource(R.string.delete_server_q, s.name), onDismiss = { deleteServer = null }) {
            scope.act(ctx, snackbar) { Core.removeOwnServer(s.id) }
        }
    }
    shareChain?.let { c ->
        ChainShareSheet(c.id, c.name, withAmnezia = c.hops.any { it.isAmnezia }, onDismiss = { shareChain = null })
    }
    shareServer?.let { s -> ServerShareSheet(s.id, s.name, onDismiss = { shareServer = null }) }
    shareGroup?.let { g -> GroupShareSheet(g.id, g.name, onDismiss = { shareGroup = null }) }
    deleteGroup?.let { g ->
        ConfirmDelete(stringResource(R.string.group_delete_q, g.name), onDismiss = { deleteGroup = null }) {
            scope.act(ctx, snackbar) { Core.deleteGroup(g.id) }
        }
    }
    if (adding) AddServerDialog(onDismiss = { adding = false }, onAdded = { adding = false })
    if (shareAll) AllShareSheet(onDismiss = { shareAll = false })
}

/** Amnezia as a hop: disabled with the reason when it is already in the chain or not set up yet. */
@Composable
private fun AmneziaPickRow(state: String, onPick: () -> Unit) {
    val status by Core.status.collectAsState()
    val enabled = state == "ready"
    GroupRow(0, 1, onClick = if (enabled) onPick else null) {
        HopDot(true, "A")
        Column(Modifier.weight(1f)) {
            val ink = if (enabled) MaterialTheme.colorScheme.onSurface else MaterialTheme.colorScheme.onSurface.copy(alpha = 0.4f)
            Text("Amnezia Premium", style = MaterialTheme.typography.bodyLarge, color = ink)
            when (state) {
                "used" -> Hint(stringResource(R.string.hop_amnezia_used))
                "setup" -> Hint(stringResource(R.string.hop_amnezia_not_set_up))
                else -> Pill("amnezia", MaterialTheme.colorScheme.tertiaryContainer, MaterialTheme.colorScheme.onTertiaryContainer, Modifier.padding(top = 4.dp))
            }
        }
        if (enabled) CountryPing(status.country.takeIf { it.isNotBlank() }, null, text = status.countryName.takeIf { it.isNotBlank() })
    }
}

/** A list row: line 1 the name (a check before it when selected) and the ⋮ menu; line 2 the details (pills or the
 * chain's path) with the status pill (ping) at its end, so the name gets the whole width. */
@Composable
private fun ListRow(
    index: Int,
    count: Int,
    selected: Boolean,
    title: String,
    onClick: () -> Unit,
    menu: List<MenuAction>,
    details: @Composable (Modifier) -> Unit,
    pill: @Composable () -> Unit,
    warning: String? = null,
) {
    GroupRow(index, count, selected = selected, onClick = onClick, compact = true) {
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                if (selected) {
                    Icon(Icons.Default.Check, null, Modifier.padding(end = 6.dp).size(18.dp), tint = MaterialTheme.colorScheme.onPrimaryContainer)
                }
                Text(
                    title, style = MaterialTheme.typography.bodyLarge, maxLines = 1, overflow = TextOverflow.Ellipsis,
                    modifier = Modifier.weight(1f),
                )
                RowMenu(menu)
            }
            Row(verticalAlignment = Alignment.CenterVertically) {
                details(Modifier.weight(1f))
                Box(Modifier.padding(start = 8.dp)) { pill() }
            }
            warning?.let { Text(it, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.error) }
        }
    }
}

/** "[DE] → [NL] VLESS · Reality": the hops' countries (Amnezia: its location; unknown: a grey dot) and the
 * protocols used. An Amnezia-only chain shows its location's name instead of repeating "Amnezia". */
@Composable
private fun ChainPath(c: ChainInfo, hostCountryOf: Map<String, String>, onPrimary: Boolean, modifier: Modifier = Modifier) {
    val fg = if (onPrimary) MaterialTheme.colorScheme.onPrimaryContainer.copy(alpha = 0.8f) else MaterialTheme.colorScheme.onSurfaceVariant
    val countries = c.hops.map { h -> if (h.isAmnezia) h.country else hostCountryOf[h.server].orEmpty() }
    val onlyAmnezia = c.hops.isNotEmpty() && c.hops.all { it.isAmnezia }
    val label = if (onlyAmnezia) {
        countryName(c.hops.first().country) ?: "Amnezia"
    } else {
        (c.hops.filter { !it.missing && !it.isAmnezia }.map { protocolLabel(it.protocol) }.distinct() +
            (if (c.hops.any { it.isAmnezia }) listOf("Amnezia") else emptyList())).joinToString(" · ")
    }
    androidx.compose.foundation.layout.FlowRow(
        modifier,
        horizontalArrangement = Arrangement.spacedBy(4.dp), verticalArrangement = Arrangement.spacedBy(2.dp),
        itemVerticalAlignment = Alignment.CenterVertically,
    ) {
        countries.forEachIndexed { i, cc ->
            if (i > 0) Text("→", color = fg, fontSize = 12.sp)
            if (cc.isNotBlank()) CountryCode(cc) else UnknownCountry()
        }
        Spacer(Modifier.width(4.dp))
        Text(label, color = fg, fontSize = 12.sp, maxLines = 1)
    }
}

@Composable
private fun RowMenu(menu: List<MenuAction>) {
    var open by remember { mutableStateOf(false) }
    Box {
        IconButton(onClick = { open = true }, modifier = Modifier.size(30.dp)) { Icon(Icons.Default.MoreVert, stringResource(R.string.more_actions)) }
        DropdownMenu(open, onDismissRequest = { open = false }) {
            menu.forEach { a -> DropdownMenuItem(text = { Text(a.label) }, onClick = { open = false; a.onClick() }) }
        }
    }
}

/** Swipe right = test, swipe left = delete (asks first); the row always springs back. */
@Composable
private fun SwipeRow(shape: androidx.compose.ui.graphics.Shape, onTest: () -> Unit, onDelete: () -> Unit, content: @Composable () -> Unit) {
    val state = rememberSwipeToDismissBoxState(confirmValueChange = { v ->
        when (v) {
            SwipeToDismissBoxValue.StartToEnd -> onTest()
            SwipeToDismissBoxValue.EndToStart -> onDelete()
            SwipeToDismissBoxValue.Settled -> {}
        }
        false
    })
    SwipeToDismissBox(
        state = state,
        modifier = Modifier.clip(shape),
        backgroundContent = {
            val toEnd = state.dismissDirection == SwipeToDismissBoxValue.StartToEnd
            val (bg, fg) = if (toEnd) {
                MaterialTheme.colorScheme.secondaryContainer to MaterialTheme.colorScheme.onSecondaryContainer
            } else {
                MaterialTheme.colorScheme.errorContainer to MaterialTheme.colorScheme.onErrorContainer
            }
            Box(
                Modifier.fillMaxSize().background(bg).padding(horizontal = 20.dp),
                contentAlignment = if (toEnd) Alignment.CenterStart else Alignment.CenterEnd,
            ) {
                Text(stringResource(if (toEnd) R.string.test else R.string.delete), color = fg, style = MaterialTheme.typography.labelLarge)
            }
        },
    ) {
        content()
    }
}

/** The last Test as a country+ping pill (the exit's country, also when it is the host's); tapping it runs a
 * test right away, failed or not. */
@Composable
fun PingPill(last: TestResult?, testing: Boolean, onPrimary: Boolean = false, onTest: () -> Unit) {
    val country = last?.country?.takeIf { it.isNotBlank() }
    Box(
        Modifier.pingGestures(last?.ip, enabled = !testing, onTest = onTest),
    ) {
        when {
            testing -> CountryPing(null, null, text = stringResource(R.string.conn_testing), onPrimary = onPrimary)
            last == null -> {} // untested: nothing (swipe right or Test all to test)
            !last.ok -> CountryPing(country, null, failed = true, text = stringResource(R.string.ping_failed))
            else -> CountryPing(country, last.ms, onPrimary = onPrimary)
        }
    }
}

@Composable
private fun ConfirmDelete(title: String, onDismiss: () -> Unit, onConfirm: () -> Unit) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(title) },
        confirmButton = {
            TextButton(onClick = { onDismiss(); onConfirm() }) { Text(stringResource(R.string.delete)) }
        },
        dismissButton = { TextButton(onClick = onDismiss) { Text(stringResource(R.string.cancel)) } },
    )
}
