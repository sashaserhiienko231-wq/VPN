package com.vpn.client.presentation

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.vpn.client.presentation.screens.HomeScreen
import com.vpn.client.presentation.theme.VPNClientTheme
import dagger.hilt.android.AndroidEntryPoint

@AndroidEntryPoint
class MainActivity : ComponentActivity() {
    
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        
        setContent {
            VPNClientTheme {
                Surface(
                    modifier = Modifier.fillMaxSize(),
                    color = MaterialTheme.colorScheme.background
                ) {
                    var isConnected by remember { mutableStateOf(false) }
                    var isConnecting by remember { mutableStateOf(false) }
                    
                    HomeScreen(
                        onConnectClick = { 
                            isConnecting.value = true
                            // TODO: Implement VPN connection logic
                        },
                        onDisconnectClick = { 
                            isConnected.value = false
                            isConnecting.value = false
                            // TODO: Implement VPN disconnection logic
                        },
                        isConnected = isConnected.value,
                        isConnecting = isConnecting.value
                    )
                }
            }
        }
    }
}
