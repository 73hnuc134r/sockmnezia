package io.nuc134r.sockmnezia.ui.screens

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.RadioButton
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.ui.Alignment
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.setValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalResources
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.LifecycleResumeEffect
import androidx.navigation.NavController
import io.nuc134r.sockmnezia.R
import io.nuc134r.sockmnezia.core.Core
import io.nuc134r.sockmnezia.core.Country
import io.nuc134r.sockmnezia.core.FetchRequest
import io.nuc134r.sockmnezia.health.DeviceStateReader
import io.nuc134r.sockmnezia.health.Severity
import io.nuc134r.sockmnezia.health.evaluate
import io.nuc134r.sockmnezia.health.worstActionable
import io.nuc134r.sockmnezia.ui.ChainStepper
import io.nuc134r.sockmnezia.ui.ThumbDock
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.expandVertically
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.shrinkVertically
import androidx.compose.foundation.layout.fillMaxSize
import io.nuc134r.sockmnezia.ui.GroupRow
import io.nuc134r.sockmnezia.ui.HopState
import io.nuc134r.sockmnezia.ui.Island
import io.nuc134r.sockmnezia.ui.RowText
import io.nuc134r.sockmnezia.ui.TipRow
import io.nuc134r.sockmnezia.ui.formatBytes
import io.nuc134r.sockmnezia.ui.theme.LocalLevels
import androidx.compose.foundation.background
import androidx.compose.ui.draw.clip
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowRight
import androidx.compose.material3.Icon
import io.nuc134r.sockmnezia.ui.Hint
import io.nuc134r.sockmnezia.ui.LocalSnackbar
import io.nuc134r.sockmnezia.ui.Routes
import io.nuc134r.sockmnezia.ui.Section
import io.nuc134r.sockmnezia.ui.act
import io.nuc134r.sockmnezia.ui.errorText
import kotlinx.coroutines.async
import kotlinx.coroutines.launch
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.delay
import kotlinx.coroutines.sync.Semaphore
import kotlinx.coroutines.sync.withPermit

@Composable
fun HomeScreen(nav: NavController) {
    val ctx = LocalContext.current
    val res = LocalResources.current
    val scope = rememberCoroutineScope()
    val snackbar = LocalSnackbar.current
    val status by Core.status.collectAsState()
    val revision by Core.revision.collectAsState()
    var countries by remember { mutableStateOf(Core.lastCountries) }
    var health by remember { mutableStateOf(Severity.OK) }
    var busy by remember { mutableStateOf(false) }

    LaunchedEffect(revision) {
        runCatching { countries = Core.countries() }
    }
    LaunchedEffect(Unit) {
        val prefs = io.nuc134r.sockmnezia.AppPrefs(ctx)
        if (prefs.checkUpdates && Core.update.value == null) {
            runCatching { Core.checkUpdate(io.nuc134r.sockmnezia.BuildConfig.VERSION_NAME, prefs.betaUpdates) }
        }
    }
    LaunchedEffect(Unit) {
        while (true) {
            Core.refreshStatus()
            delay(3000)
        }
    }
    LifecycleResumeEffect(Unit) {
        DeviceStateReader.unusedRestrictions(ctx) { u -> health = evaluate(DeviceStateReader.read(ctx, u)).worstActionable() }
        onPauseOrDispose { }
    }
    var servers by remember { mutableStateOf(Core.lastServers) }
    var testingHops by remember { mutableStateOf(setOf<String>()) }
    LaunchedEffect(revision) { runCatching { servers = Core.ownServers() } }

    Column(Modifier.fillMaxSize()) {
    Column(Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(top = 12.dp, bottom = 8.dp)) {
        val lastError = status.lastError?.takeIf { !status.running }
        AnimatedVisibility(lastError != null, enter = expandVertically() + fadeIn(), exit = shrinkVertically() + fadeOut()) {
            lastError?.let { Island { TipRow(errorText(ctx, it), warn = true) } }
        }
        AnimatedVisibility(status.authFailures > 0, enter = expandVertically() + fadeIn(), exit = shrinkVertically() + fadeOut()) {
            Island { TipRow(pluralStringResource(R.plurals.auth_failures, status.authFailures.toInt(), status.authFailures.toInt()), warn = true) }
        }

        // Sites see the entry server's address: apps that report the device's IP can get it blocked (D45).
        val probe by Core.probe.collectAsState()
        val exposed = (probe as? io.nuc134r.sockmnezia.core.Probe.Done)?.result?.takeIf { it.exitIsEntry }
        AnimatedVisibility(exposed != null, enter = expandVertically() + fadeIn(), exit = shrinkVertically() + fadeOut()) {
            Island { TipRow(stringResource(R.string.exit_is_entry, exposed?.ip.orEmpty()), warn = true) }
        }

        // The active chain (or single server): name, then the hops with country, ping and pills.
        Section(stringResource(when {
            status.groupId != null -> R.string.active_group
            status.serverId != null -> R.string.active_server
            else -> R.string.active_chain
        })) {
            if (status.chainId == null && status.serverId == null && status.groupId == null) {
                Hint(stringResource(R.string.chain_none))
                FilledTonalButton(onClick = { nav.navigate(Routes.chain(Routes.NEW)) }) { Text(stringResource(R.string.chain_new)) }
            } else {
                // A single server is its one hop; only a chain gets a title.
                if (status.chainId != null) Text(status.chainName ?: stringResource(R.string.chain), style = MaterialTheme.typography.titleLarge)
                ChainStepper(status.hops, Modifier.padding(top = 4.dp)) { i ->
                    val h = status.hops[i]
                    val last = servers.firstOrNull { it.id == h.server }?.last
                    val sid = h.server
                    HopState(
                        country = status.chainCountries.getOrNull(i)?.takeIf { it.isNotBlank() } ?: h.country.takeIf { it.isNotBlank() },
                        ms = last?.takeIf { it.ok }?.ms,
                        failed = last != null && !last.ok,
                        stalled = last?.stalled == true,
                        ip = last?.ip?.takeIf { it.isNotBlank() },
                        testing = sid != null && sid in testingHops,
                        onTest = sid?.let { id ->
                            {
                                if (id !in testingHops) scope.launch {
                                    testingHops = testingHops + id
                                    runCatching { Core.testSaved(serverId = id) }
                                    runCatching { servers = Core.ownServers() }
                                    testingHops = testingHops - id
                                }
                            }
                        },
                    )
                }
                status.chainError?.let { TipRow(errorText(ctx, it), warn = true) }
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.padding(top = 4.dp)) {
                    status.chainId?.let { id ->
                        FilledTonalButton(onClick = { nav.navigate(Routes.chain(id)) }) { Text(stringResource(R.string.chain_edit_full)) }
                    }
                    status.serverId?.let { id ->
                        FilledTonalButton(onClick = { nav.navigate(Routes.server(id)) }) { Text(stringResource(R.string.chain_edit)) }
                    }
                    status.groupId?.let { id ->
                        FilledTonalButton(onClick = { nav.navigate(Routes.group(id)) }) { Text(stringResource(R.string.chain_edit)) }
                    }
                }
            }
        }

        AnimatedVisibility(status.running, enter = expandVertically() + fadeIn(), exit = shrinkVertically() + fadeOut()) {
            Row(Modifier.padding(horizontal = 12.dp, vertical = 6.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                TrafficTile("↓ " + stringResource(R.string.stats_received), formatBytes(status.down), Modifier.weight(1f))
                TrafficTile("↑ " + stringResource(R.string.stats_sent), formatBytes(status.up), Modifier.weight(1f))
            }
        }

        if (status.amneziaHop > 0) {
            Section(stringResource(R.string.amnezia)) {
                if (status.hops.size > 1) Hint(stringResource(R.string.hop_of, status.amneziaHop, status.hops.size))
                if (!status.hasKey || !status.hasGatewayKey) {
                    Hint(stringResource(R.string.amnezia_not_set_up))
                    FilledTonalButton(onClick = { nav.navigate(Routes.AMNEZIA) }) { Text(stringResource(R.string.amnezia_set_up)) }
                } else {
                    var showPingDialog by remember { mutableStateOf(false) }
                    val onPick: (String) -> Unit = { code ->
                        busy = true
                        scope.act(ctx, snackbar, ok = res.getString(R.string.config_updated)) {
                            try { Core.fetch(FetchRequest(country = code)) } finally { busy = false }
                        }
                    }
                    androidx.compose.foundation.layout.FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        CountryPicker(status.country, status.countryName, countries, enabled = !busy, onPick = onPick)
                        OutlinedButton(enabled = !busy && countries.isNotEmpty(), onClick = { showPingDialog = true }) {
                            Text(stringResource(R.string.location_find_fastest))
                        }
                    }
                    if (showPingDialog) {
                        LocationPingDialog(
                            countries = countries,
                            onPick = { code -> showPingDialog = false; onPick(code) },
                            onDismiss = { showPingDialog = false },
                        )
                    }
                    status.subscriptionTo?.takeIf { it.isNotBlank() }?.let { Hint(stringResource(R.string.subscription_until, it.take(10))) }
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        OutlinedButton(enabled = !busy, onClick = {
                            busy = true
                            scope.act(ctx, snackbar, ok = res.getString(R.string.config_updated)) {
                                try { Core.fetch() } finally { busy = false }
                            }
                        }) { Text(stringResource(R.string.refresh_config)) }
                        TextButton(onClick = { nav.navigate(Routes.AMNEZIA) }) { Text(stringResource(R.string.amnezia_settings)) }
                    }
                }
            }
        }
        if (Core.update.collectAsState().value?.newer == true) {
            Section(stringResource(R.string.updates)) { UpdateCard() }
        }
        if (health != Severity.OK) {
            Island {
                GroupRow(0, 1, onClick = { nav.navigate(Routes.HEALTH) }) {
                    RowText(stringResource(R.string.title_health), Modifier.weight(1f), subtitle = stringResource(R.string.health_summary_bad))
                    Icon(Icons.AutoMirrored.Filled.KeyboardArrowRight, null, tint = if (health == Severity.PROBLEM) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.onSurfaceVariant)
                }
            }
        }
    }
    ThumbDock()
    }
}

@Composable
private fun TrafficTile(label: String, value: String, modifier: Modifier = Modifier) {
    Column(
        modifier.clip(androidx.compose.foundation.shape.RoundedCornerShape(20.dp)).background(LocalLevels.current.island).padding(horizontal = 16.dp, vertical = 12.dp),
    ) {
        Text(label, style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        Text(value, style = MaterialTheme.typography.titleMedium)
    }
}

@Composable
private fun CountryPicker(code: String, name: String, countries: List<Country>, enabled: Boolean, onPick: (String) -> Unit) {
    var open by remember { mutableStateOf(false) }
    Box {
        OutlinedButton(enabled = enabled && countries.isNotEmpty(), onClick = { open = true }) {
            Text(if (code.isBlank()) stringResource(R.string.location_default) else "${name.ifBlank { code }} (${code.uppercase()})")
        }
        DropdownMenu(open, onDismissRequest = { open = false }) {
            countries.sortedBy { it.name }.forEach { c ->
                DropdownMenuItem(text = { Text("${c.name} (${c.code.uppercase()})") }, onClick = {
                    open = false
                    onPick(c.code)
                })
            }
        }
    }
}

/** One location's ping measurement: up to 3 attempts, the lowest successful ms kept so far. */
private data class LocationPing(val bestMs: Long? = null, val attempts: Int = 0) {
    val failed get() = attempts >= PingAttempts && bestMs == null
}

private const val PingAttempts = 3
private const val PingConcurrency = 4

/** Pings every available location (up to [PingAttempts] times each, [PingConcurrency] at once) and lists them
 * sorted by the lowest ping found so far, updating live as attempts complete. Tapping a location with a
 * successful ping applies it and closes the dialog. */
@Composable
private fun LocationPingDialog(countries: List<Country>, onPick: (String) -> Unit, onDismiss: () -> Unit) {
    val results = remember { mutableStateMapOf<String, LocationPing>() }
    LaunchedEffect(countries) {
        val semaphore = Semaphore(PingConcurrency)
        countries.map { c ->
            async {
                semaphore.withPermit {
                    var best: Long? = null
                    repeat(PingAttempts) { attempt ->
                        val ms = runCatching { Core.pingCountry(c.code) }.getOrNull()
                        if (ms != null) best = best?.let { minOf(it, ms) } ?: ms
                        results[c.code] = LocationPing(best, attempt + 1)
                    }
                }
            }
        }.awaitAll()
    }
    AlertDialog(
        onDismissRequest = onDismiss,
        confirmButton = { TextButton(onClick = onDismiss) { Text(stringResource(R.string.back)) } },
        title = { Text(stringResource(R.string.location_fastest_title)) },
        text = {
            val sorted = countries.sortedWith(
                compareBy({ results[it.code]?.bestMs == null }, { results[it.code]?.bestMs ?: Long.MAX_VALUE }),
            )
            LazyColumn {
                items(sorted, key = { it.code }) { c ->
                    val r = results[c.code] ?: LocationPing()
                    Row(
                        Modifier.fillMaxWidth().clickable(enabled = r.bestMs != null) { onPick(c.code) }.padding(vertical = 10.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Text("${c.name} (${c.code.uppercase()})", Modifier.weight(1f))
                        Text(
                            when {
                                r.bestMs != null -> stringResource(R.string.conn_ping, r.bestMs.toInt())
                                r.failed -> stringResource(R.string.location_ping_failed)
                                else -> stringResource(R.string.location_ping_testing)
                            },
                            style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
            }
        },
    )
}
