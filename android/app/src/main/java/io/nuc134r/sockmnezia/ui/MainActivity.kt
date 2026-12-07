package io.nuc134r.sockmnezia.ui

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.tween
import androidx.compose.animation.expandVertically
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.shrinkVertically
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.ui.Alignment
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.automirrored.filled.List
import androidx.compose.material.icons.filled.DateRange
import androidx.compose.material.icons.filled.Home
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import io.nuc134r.sockmnezia.ui.theme.LocalLevels
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.navigation.NavType
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import androidx.navigation.navArgument
import io.nuc134r.sockmnezia.R
import androidx.lifecycle.lifecycleScope
import kotlinx.coroutines.launch
import io.nuc134r.sockmnezia.core.Core
import io.nuc134r.sockmnezia.ui.screens.AboutScreen
import io.nuc134r.sockmnezia.ui.screens.AmneziaScreen
import io.nuc134r.sockmnezia.ui.screens.ChainEditScreen
import io.nuc134r.sockmnezia.ui.screens.HealthScreen
import io.nuc134r.sockmnezia.ui.screens.HomeScreen
import io.nuc134r.sockmnezia.ui.screens.LogsScreen
import io.nuc134r.sockmnezia.ui.screens.RoutingScreen
import io.nuc134r.sockmnezia.ui.screens.StatsScreen
import io.nuc134r.sockmnezia.ui.screens.RuleEditorScreen
import io.nuc134r.sockmnezia.ui.screens.ServerEditScreen
import io.nuc134r.sockmnezia.ui.screens.SettingsScreen
import io.nuc134r.sockmnezia.ui.screens.VpnAppsScreen
import io.nuc134r.sockmnezia.ui.theme.SockmneziaTheme

object Routes {
    const val HOME = "home"
    const val ROUTING = "routing"
    const val SETTINGS = "settings"
    const val AMNEZIA = "amnezia"
    const val HEALTH = "health"
    const val LOGS = "logs"
    const val ABOUT = "about"
    const val RULE = "rule/{index}"
    const val CHAIN = "chain/{id}"
    const val SELECT = "select"
    const val PICK_HOP = "pick_hop/{amz}"
    fun pickHop(amnezia: String) = "pick_hop/$amnezia"
    const val VPN_APPS = "vpn_apps/{mode}"
    fun vpnApps(mode: String) = "vpn_apps/$mode"
    const val SERVER = "server/{id}"
    const val GROUP = "group/{id}"
    fun group(id: String) = "group/$id"
    fun server(id: String) = "server/$id"
    /** Chain route argument for a new chain. */
    const val NEW = "new"
    fun chain(id: String) = "chain/$id"
    fun rule(index: Int) = "rule/$index"
    const val STATS = "stats"
    val tabs = setOf(HOME, SELECT, STATS, ROUTING, SETTINGS)
}

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        runCatching { Core.init(applicationContext) }
        io.nuc134r.sockmnezia.ui.theme.UiPrefs.wallpaperColors.value = io.nuc134r.sockmnezia.AppPrefs(this).wallpaperColors
        lifecycleScope.launch { Core.warmUp() }
        setContent { SockmneziaTheme { AppRoot() } }
    }

    override fun onResume() {
        super.onResume()
        runCatching { Core.refreshStatus() }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun AppRoot() {
    val nav = rememberNavController()
    val snackbar = remember { SnackbarHostState() }
    val entry by nav.currentBackStackEntryAsState()
    val route = entry?.destination?.route ?: Routes.HOME
    CompositionLocalProvider(LocalSnackbar provides snackbar) {
        val levels = LocalLevels.current
        Scaffold(
            containerColor = levels.screen,
            bottomBar = {
                // Slides away on detail screens instead of vanishing, so their content doesn't jump.
                AnimatedVisibility(
                    route in Routes.tabs,
                    enter = expandVertically(expandFrom = Alignment.Top) + fadeIn(),
                    exit = shrinkVertically(shrinkTowards = Alignment.Top) + fadeOut(),
                ) {
                    NavigationBar(containerColor = levels.nav) {
                        listOf(
                            Triple(Routes.HOME, Icons.Default.Home, R.string.tab_home),
                            Triple(Routes.SELECT, DnsIcon, R.string.tab_servers),
                            Triple(Routes.STATS, StatsIcon, R.string.tab_stats),
                            Triple(Routes.ROUTING, RoutingIcon, R.string.tab_routing),
                            Triple(Routes.SETTINGS, Icons.Default.Settings, R.string.tab_settings),
                        ).forEach { (r, icon, label) ->
                            NavigationBarItem(
                                selected = route == r,
                                onClick = {
                                    nav.navigate(r) {
                                        popUpTo(Routes.HOME) { saveState = true }
                                        launchSingleTop = true
                                        restoreState = true
                                    }
                                },
                                icon = { Icon(icon, null) },
                                label = { Text(stringResource(label)) },
                            )
                        }
                    }
                }
            },
            snackbarHost = { SnackbarHost(snackbar) },
        ) { pad ->
            NavHost(
                nav, startDestination = Routes.HOME, modifier = Modifier.padding(pad),
                // Between tabs a quick fade; into a detail screen a slide from the right, back the other way.
                enterTransition = {
                    if (tabSwitch()) fadeIn(tween(180)) + scaleIn(tween(180), initialScale = 0.97f)
                    else slideInHorizontally(tween(260)) { it / 4 } + fadeIn(tween(260))
                },
                exitTransition = {
                    if (tabSwitch()) fadeOut(tween(120)) else slideOutHorizontally(tween(260)) { -it / 8 } + fadeOut(tween(200))
                },
                popEnterTransition = {
                    if (tabSwitch()) fadeIn(tween(180)) + scaleIn(tween(180), initialScale = 0.97f)
                    else slideInHorizontally(tween(260)) { -it / 8 } + fadeIn(tween(260))
                },
                popExitTransition = {
                    if (tabSwitch()) fadeOut(tween(120)) else slideOutHorizontally(tween(260)) { it / 4 } + fadeOut(tween(200))
                },
            ) {
                composable(Routes.HOME) { Screen(nav, null) { HomeScreen(nav) } }
                composable(Routes.STATS) { Screen(nav, R.string.title_stats) { StatsScreen() } }
                composable(Routes.ROUTING) { Screen(nav, R.string.title_routing) { RoutingScreen(nav) } }
                composable(Routes.SETTINGS) { Screen(nav, R.string.title_settings) { SettingsScreen(nav) } }
                composable(Routes.AMNEZIA) { Screen(nav, R.string.title_amnezia, back = true) { AmneziaScreen() } }
                composable(Routes.HEALTH) { Screen(nav, R.string.title_health, back = true) { HealthScreen() } }
                composable(Routes.LOGS) { Screen(nav, R.string.title_logs, back = true) { LogsScreen() } }
                composable(Routes.ABOUT) { Screen(nav, R.string.title_about, back = true) { AboutScreen() } }
                composable(Routes.SELECT) { Screen(nav, R.string.tab_servers) { SelectScreen(nav) } }
                composable(Routes.PICK_HOP, arguments = listOf(navArgument("amz") { type = NavType.StringType })) {
                    Screen(nav, R.string.chain_add_hop, back = true) { SelectScreen(nav, pickHop = it.arguments?.getString("amz") ?: "setup") }
                }
                composable(Routes.VPN_APPS, arguments = listOf(navArgument("mode") { type = NavType.StringType })) {
                    Screen(nav, R.string.vpn_apps, back = true) { VpnAppsScreen(nav, it.arguments?.getString("mode") ?: "only") }
                }
                composable(Routes.SERVER, arguments = listOf(navArgument("id") { type = NavType.StringType })) {
                    Screen(nav, R.string.title_server, back = true) { ServerEditScreen(nav, it.arguments?.getString("id") ?: Routes.NEW) }
                }
                composable(Routes.GROUP, arguments = listOf(navArgument("id") { type = NavType.StringType })) {
                    Screen(nav, R.string.title_group, back = true) { io.nuc134r.sockmnezia.ui.screens.GroupEditScreen(nav, it.arguments?.getString("id") ?: Routes.NEW) }
                }
                composable(Routes.CHAIN, arguments = listOf(navArgument("id") { type = NavType.StringType })) {
                    Screen(nav, R.string.title_chain, back = true) { ChainEditScreen(nav, it.arguments?.getString("id") ?: Routes.NEW) }
                }
                composable(Routes.RULE, arguments = listOf(navArgument("index") { type = NavType.IntType })) {
                    Screen(nav, R.string.title_rule, back = true) { RuleEditorScreen(nav, it.arguments?.getInt("index") ?: -1) }
                }
            }
        }
    }
}

/** Both ends of a navigation are tabs (bottom bar), not a detail screen. */
private fun androidx.compose.animation.AnimatedContentTransitionScope<androidx.navigation.NavBackStackEntry>.tabSwitch() =
    initialState.destination.route in Routes.tabs && targetState.destination.route in Routes.tabs

/** A screen with its own top bar (none for Home), so the bar moves with the screen's transition (D43). */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun Screen(nav: androidx.navigation.NavController, title: Int?, back: Boolean = false, content: @Composable () -> Unit) {
    val levels = LocalLevels.current
    Column(Modifier.fillMaxSize().background(levels.screen)) {
        if (title != null) {
            TopAppBar(
                windowInsets = WindowInsets(0),
                colors = TopAppBarDefaults.topAppBarColors(containerColor = levels.screen, scrolledContainerColor = levels.screen),
                title = { Text(stringResource(title)) },
                navigationIcon = {
                    if (back) {
                        IconButton(onClick = { nav.popBackStack() }) {
                            Icon(Icons.AutoMirrored.Filled.ArrowBack, stringResource(R.string.back))
                        }
                    }
                },
            )
        }
        Box(Modifier.weight(1f).fillMaxWidth()) { content() }
    }
}

/** Material "bar_chart". */
val StatsIcon by lazy { pathIcon("BarChart", "M5,9.2h3V19H5V9.2zM10.6,5h2.8v14h-2.8V5zM16.2,13H19v6h-2.8v-6z") }

/** Material "call_split" (a fork: traffic going one way or another). */
val RoutingIcon by lazy {
    pathIcon("CallSplit", "M14,4l2.29,2.29 -2.88,2.88 1.42,1.42 2.88,-2.88L20,10L20,4zM10,4L4,4v6l2.29,-2.29 4.71,4.7L11,20h2v-8.41l-5.29,-5.3z")
}
